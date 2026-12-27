// The extraction and snapshot de-duplication rules follow CodexScope v0.1.9.
// Only usage metadata survives a scan. Never store the raw payload.
package usage

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/gob"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/klauspost/compress/zstd"
	"github.com/tidwall/gjson"
)

type event struct {
	Time        int64
	Session     string
	Model       string
	Project     string
	Dir         string
	Delta       Usage
	Snapshot    Usage
	HasSnapshot bool
}
type state struct {
	Session, Model, Project, Dir string
	Last                         Usage
	HasLast                      bool
}
type fileData struct {
	Size, Modified int64
	Fingerprint    string
	State          state
	Events         []event
	Skipped        int
	Partial        bool
}
type cache map[string]*fileData

// Each row stores the time relative to Base, project and model indices,
// followed by input, cached input, output, reasoning output and total.
type Report struct {
	Revision     uint64          `json:"revision"`
	Unchanged    bool            `json:"unchanged,omitempty"`
	Prefix       int             `json:"prefix,omitempty"`
	AsOf         int64           `json:"asOf"`
	Base         int64           `json:"base"`
	Projects     []string        `json:"projects"`
	Models       []string        `json:"models"`
	Records      [][8]int64      `json:"records"`
	Files        int             `json:"files"`
	Skipped      int             `json:"skipped"`
	Inaccessible int             `json:"inaccessible"`
	Pricing      json.RawMessage `json:"pricing,omitempty"`
}

type Store struct {
	root, cacheFile string
	mu              sync.Mutex
	files           cache
	last            Report
	pendingSave     bool
	lastSave        time.Time
	lastScan        time.Time
	future          int64
}

func digest(v string) string {
	h := sha256.Sum256([]byte(v))
	return hex.EncodeToString(h[:12])
}

func New(root, dir string) *Store {
	if root != "" {
		root = filepath.Clean(root)
	}
	s := &Store{root: root}
	if dir != "" {
		s.cacheFile = filepath.Join(dir, "counts-v1-"+digest(root)+".gob")
	}
	return s
}

func (s *Store) load() {
	if s.files != nil {
		return
	}
	s.files = make(cache)
	if s.cacheFile == "" {
		return
	}
	f, err := os.Open(s.cacheFile)
	if err != nil {
		return
	}
	defer f.Close()
	var existing cache
	if gob.NewDecoder(bufio.NewReader(f)).Decode(&existing) == nil && existing != nil {
		s.files = existing
	}
}
func (s *Store) save() {
	if s.cacheFile == "" {
		return
	}
	dir := filepath.Dir(s.cacheFile)
	if os.MkdirAll(dir, 0700) != nil {
		return
	}
	f, err := os.CreateTemp(dir, ".usage-*")
	if err != nil {
		return
	}
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	err = gob.NewEncoder(w).Encode(s.files)
	if err == nil {
		err = w.Flush()
	}
	closeErr := f.Close()
	if err == nil && closeErr == nil {
		_ = os.Rename(f.Name(), s.cacheFile)
	}
}

func (s *state) context(line []byte, meta bool) {
	if meta {
		if id := gjson.GetBytes(line, "payload.id").String(); id != "" {
			s.Session = digest(id)
		}
	}
	if m := gjson.GetBytes(line, "payload.model").String(); m != "" {
		s.Model = strings.Clone(m)
	}
	if cwd := gjson.GetBytes(line, "payload.cwd").String(); cwd != "" {
		// WSL logs can use either slash convention even when read on another OS.
		name := strings.TrimRight(strings.ReplaceAll(cwd, "\\", "/"), "/")
		s.Dir = digest(name)
		s.Project = strings.Clone(name[strings.LastIndexByte(name, '/')+1:])
	}
}
func (f *fileData) consume(line []byte) {
	if len(line) == 0 {
		return
	}
	s := &f.State
	switch gjson.GetBytes(line, "type").String() {
	case "session_meta":
		s.context(line, true)
	case "turn_context":
		s.context(line, false)
	case "event_msg":
		if gjson.GetBytes(line, "payload.type").String() != "token_count" {
			return
		}
		if !gjson.ValidBytes(line) {
			f.Skipped++
			return
		}
		ts, err := time.Parse(time.RFC3339Nano, gjson.GetBytes(line, "timestamp").String())
		if err != nil {
			f.Skipped++
			return
		}
		last, hasLast := usageSnapshotResult(gjson.GetBytes(line, "payload.info.last_token_usage"))
		snap, hasSnap := usageSnapshotResult(gjson.GetBytes(line, "payload.info.total_token_usage"))
		use, ok := last, hasLast
		if hasSnap && s.HasLast {
			use, ok = usageDelta(snap, s.Last)
		}
		if hasSnap {
			s.Last = snap
			s.HasLast = true
		}
		if !ok {
			return
		}
		// Older clients sometimes omit total_tokens entirely.
		if use.Total == 0 && !gjson.GetBytes(line, "payload.info.last_token_usage.total_tokens").Exists() && !gjson.GetBytes(line, "payload.info.total_token_usage.total_tokens").Exists() {
			use.Total = use.Input + use.Output
		}
		f.Events = append(f.Events, event{ts.UnixMilli(), s.Session, s.Model, s.Project, s.Dir, use, snap, hasSnap})
	}
}

func (f *fileData) parse(src io.Reader) error {
	r := bufio.NewReaderSize(src, 128<<10)
	for {
		line, err := r.ReadSlice('\n')
		if errors.Is(err, bufio.ErrBufferFull) {
			// Skip large media and tool events without buffering their contents.
			kind := gjson.GetBytes(line, "type").String()
			keep := kind == "session_meta" || kind == "turn_context" || (kind == "event_msg" && gjson.GetBytes(line, "payload.type").String() == "token_count")
			var head []byte
			if keep {
				head = bytes.Clone(line)
			}
			for errors.Is(err, bufio.ErrBufferFull) {
				line, err = r.ReadSlice('\n')
				if keep && len(head) < 4<<20 {
					head = append(head, line...)
				}
			}
			line = head
		}
		if len(line) > 0 {
			if err == io.EOF && !gjson.ValidBytes(line) {
				f.Partial = true
			} else {
				f.consume(line)
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// Verify an append against the old boundary. Rewrites and truncated files
// must be parsed from scratch, even when the new file is larger.
func boundary(src *os.File, end int64) string {
	if end <= 0 {
		return ""
	}
	h := sha256.New()
	for _, pos := range []int64{0, max(0, end-4096)} {
		n := min(4096, end-pos)
		if _, err := io.CopyN(h, io.NewSectionReader(src, pos, n), n); err != nil {
			return ""
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}
func readFile(path string, old *fileData) (*fileData, error) {
	src, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer src.Close()
	st, err := src.Stat()
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() {
		return nil, errors.New("not a regular log")
	}
	size := st.Size()
	result := &fileData{Size: size, Modified: st.ModTime().UnixNano(), State: state{Session: digest(strings.TrimSuffix(filepath.Base(path), ".zst")), Model: "unknown"}}
	compressed := strings.HasSuffix(path, ".zst")
	var begin int64
	if !compressed && old != nil && !old.Partial && old.Size < size && old.Fingerprint != "" && old.Fingerprint == boundary(src, old.Size) {
		var last [1]byte
		if _, err = src.ReadAt(last[:], old.Size-1); err == nil && last[0] == '\n' {
			begin = old.Size
			result.Events = old.Events[:len(old.Events):len(old.Events)]
			result.State = old.State
			result.Skipped = old.Skipped
		}
	}
	var stream io.Reader = io.NewSectionReader(src, begin, size-begin)
	if compressed {
		decoder, err := zstd.NewReader(stream, zstd.WithDecoderConcurrency(1), zstd.WithDecoderMaxMemory(256<<20))
		if err != nil {
			return nil, err
		}
		defer decoder.Close()
		stream = decoder
	} else {
		result.Fingerprint = boundary(src, size)
	}
	if err = result.parse(stream); err != nil {
		return nil, err
	}
	return result, nil
}

type inputFile struct {
	path, key string
	data      *fileData
	dirty     bool
}

func (s *Store) scan() ([]inputFile, int, bool, error) {
	var inputs []inputFile
	inaccessible := 0
	for _, dir := range []string{"sessions", "archived_sessions"} {
		root := filepath.Join(s.root, dir)
		if _, err := os.Stat(root); os.IsNotExist(err) {
			continue
		}
		err := filepath.WalkDir(root, func(path string, e fs.DirEntry, err error) error {
			if err != nil {
				inaccessible++
				return nil
			}
			if e.IsDir() || !e.Type().IsRegular() || !(strings.HasSuffix(path, ".jsonl") || strings.HasSuffix(path, ".jsonl.zst")) {
				return nil
			}
			info, err := e.Info()
			if err != nil {
				inaccessible++
				return nil
			}
			key := digest(path)
			old := s.files[key]
			changed := old == nil || old.Modified != info.ModTime().UnixNano() || old.Size != info.Size()
			inputs = append(inputs, inputFile{path, key, old, changed})
			return nil
		})
		if err != nil {
			return nil, 0, false, err
		}
	}
	work := make(chan int)
	var wg sync.WaitGroup
	for range min(6, runtime.GOMAXPROCS(0), len(inputs)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range work {
				item := &inputs[i]
				parsed, err := readFile(item.path, item.data)
				if err != nil {
					item.data = nil
					continue
				}
				item.data = parsed
			}
		}()
	}
	for i := range inputs {
		if inputs[i].dirty {
			work <- i
		}
	}
	close(work)
	wg.Wait()
	next := make(cache, len(inputs))
	changed := len(s.files) != len(inputs)
	s.pendingSave = s.pendingSave || changed
	for _, item := range inputs {
		if item.dirty {
			s.pendingSave = true
			old := s.files[item.key]
			if old == nil || item.data == nil || old.Skipped != item.data.Skipped || !slices.Equal(old.Events, item.data.Events) {
				changed = true
			}
		}
		if item.data == nil {
			inaccessible++
			continue
		}
		next[item.key] = item.data
	}
	if inaccessible > 0 && len(next) == 0 {
		return nil, 0, false, errors.New("无法读取 Codex 日志，请检查目录权限和压缩文件。")
	}
	s.files = next
	return inputs, inaccessible, changed, nil
}

func (s *Store) Read() (Report, error) { return s.ReadSince(0) }

// ReadSince only omits rows the caller confirms it already has. A missed
// response or reloaded window automatically recovers a complete snapshot.
func (s *Store) ReadSince(revision uint64) (Report, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.readLocked(revision)
}

func (s *Store) readLocked(revision uint64) (Report, error) {
	if s.root == "" {
		return Report{}, errors.New("无法定位本机 Codex 日志")
	}
	s.load()
	inputs, failed, changed, err := s.scan()
	if err != nil {
		return Report{}, err
	}
	// A live session can append several times per second. Disk state is only
	// an acceleration cache. Coalesce writes without delaying the live view.
	if s.pendingSave && (revision == 0 || time.Since(s.lastSave) >= 2*time.Minute) {
		s.save()
		s.lastSave = time.Now()
		s.pendingSave = false
	}
	s.lastScan = time.Now()
	now := s.lastScan.UnixMilli()
	previous := s.last
	if revision != 0 && revision == previous.Revision && !changed &&
		failed == previous.Inaccessible && now >= previous.AsOf && (s.future == 0 || now < s.future) {
		return Report{Unchanged: true, Revision: revision, AsOf: now, Files: previous.Files, Skipped: previous.Skipped, Inaccessible: failed}, nil
	}
	s.future = 0
	result := Report{Revision: previous.Revision + 1, AsOf: now, Records: make([][8]int64, 0), Files: len(s.files), Inaccessible: failed}
	type snapshot struct {
		sid, model string
		sum        Usage
	}
	seen := map[snapshot]bool{}
	names := map[string]map[string]string{}
	projects, models := map[string]int64{}, map[string]int64{}
	idx := func(m map[string]int64, list *[]string, name string) int64 {
		if id, ok := m[name]; ok {
			return id
		}
		id := int64(len(*list))
		m[name] = id
		*list = append(*list, name)
		return id
	}
	for _, input := range inputs {
		f := input.data
		if f == nil {
			continue
		}
		result.Skipped += f.Skipped
		for _, e := range f.Events {
			if e.Time > now && (s.future == 0 || e.Time < s.future) {
				s.future = e.Time
			}
			if e.Time > result.AsOf || e.Time < 946684800000 {
				result.Skipped++
				continue
			}
			k := snapshot{e.Session, e.Model, e.Snapshot}
			if e.HasSnapshot && seen[k] {
				continue
			}
			if e.HasSnapshot {
				seen[k] = true
			}
			name := e.Project
			if name == "" {
				name = "未归类"
			}
			if names[name] == nil {
				names[name] = make(map[string]string)
			}
			if _, ok := names[name][e.Dir]; !ok {
				label := name
				if n := len(names[name]); n > 0 {
					label = fmt.Sprintf("%s (%d)", name, n+1)
				}
				names[name][e.Dir] = label
			}
			p := idx(projects, &result.Projects, names[name][e.Dir])
			m := idx(models, &result.Models, e.Model)
			u := e.Delta
			result.Records = append(result.Records, [8]int64{e.Time, p, m, u.Input, u.Cached, u.Output, u.Reasoning, u.Total})
		}
	}
	sort.SliceStable(result.Records, func(i, j int) bool { return result.Records[i][0] < result.Records[j][0] })
	if len(result.Records) > 0 {
		result.Base = result.Records[0][0]
		for i := range result.Records {
			result.Records[i][0] -= result.Base
		}
	}
	s.last = result
	if revision != 0 && revision == previous.Revision && result.Base == previous.Base {
		for result.Prefix < min(len(previous.Records), len(result.Records)) && previous.Records[result.Prefix] == result.Records[result.Prefix] {
			result.Prefix++
		}
		result.Records = result.Records[result.Prefix:]
	}
	return result, nil
}

// Today shares the window's latest sorted snapshot. Once the window stops
// polling, the tray keeps the same incremental reader alive.
func (s *Store) Today() (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if time.Since(s.lastScan) >= 3*time.Second {
		if _, err := s.readLocked(s.last.Revision); err != nil {
			return 0, err
		}
	}
	return s.last.today(time.Now()), nil
}

func (r Report) today(now time.Time) int64 {
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).UnixMilli() - r.Base
	end := now.UnixMilli() - r.Base
	idx := sort.Search(len(r.Records), func(i int) bool { return r.Records[i][0] >= start })
	var sum int64
	for _, row := range r.Records[idx:] {
		if row[0] > end {
			break
		}
		sum += row[7]
	}
	return sum
}
