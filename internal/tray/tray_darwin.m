#import <Cocoa/Cocoa.h>

extern void cuShowDashboard(void);
extern void cuQuit(void);

@interface CUStatus : NSObject
@property(nonatomic,strong) NSStatusItem *item;
@property(nonatomic,strong) NSTextField *number;
@end
@implementation CUStatus
- (void)open:(id)sender { cuShowDashboard(); }
- (void)quit:(id)sender { cuQuit(); }
- (void)install {
    self.item = [NSStatusBar.systemStatusBar statusItemWithLength:NSVariableStatusItemLength];
    NSStatusBarButton *button = self.item.button;
    button.image = [NSImage imageWithSystemSymbolName:@"chart.bar.fill" accessibilityDescription:@"CodexUsage"];
    button.imagePosition = NSImageRight;
    button.font = [NSFont monospacedDigitSystemFontOfSize:13 weight:NSFontWeightMedium];
    button.accessibilityLabel = @"CodexUsage 今日用量";
    button.toolTip = @"CodexUsage";
    NSMenu *menu = [[NSMenu alloc] initWithTitle:@"CodexUsage"];
    NSView *card = [[NSView alloc] initWithFrame:NSMakeRect(0,0,232,70)];
    NSTextField *heading = [NSTextField labelWithString:@"今日 Token 用量"];
    heading.font = [NSFont systemFontOfSize:12 weight:NSFontWeightMedium];
    heading.textColor = NSColor.secondaryLabelColor;
    heading.frame = NSMakeRect(16,43,200,17);
    [card addSubview:heading];
    self.number = [NSTextField labelWithString:@"正在读取"];
    self.number.font = [NSFont fontWithName:@"DINAlternate-Bold" size:27] ?:
        [NSFont monospacedDigitSystemFontOfSize:25 weight:NSFontWeightSemibold];
    self.number.frame = NSMakeRect(16,5,202,34);
    [card addSubview:self.number];
    NSMenuItem *summary = [[NSMenuItem alloc] init];
    summary.view = card;
    [menu addItem:summary];
    [menu addItem:NSMenuItem.separatorItem];
    [menu addItemWithTitle:@"打开看板" action:@selector(open:) keyEquivalent:@""].target = self;
    [menu addItemWithTitle:@"退出 CodexUsage" action:@selector(quit:) keyEquivalent:@"q"].target = self;
    self.item.menu = menu;
}
@end

static CUStatus *status;
void cuInstall(void) {
    dispatch_async(dispatch_get_main_queue(), ^{
        status = [CUStatus new];
        [status install];
    });
}
void cuSetTotal(const char *value, const char *compact) {
    @autoreleasepool {
        NSString *text = [NSString stringWithUTF8String:value];
        NSString *shortText = [NSString stringWithUTF8String:compact];
        dispatch_async(dispatch_get_main_queue(), ^{
            status.number.stringValue = text;
            NSStatusBarButton *button = status.item.button;
            if (![button.title isEqualToString:shortText]) button.title = shortText;
            button.accessibilityLabel = [@"CodexUsage 今日 Token 用量 " stringByAppendingString:text];
        });
    }
}
void cuRemove(void) {
    dispatch_async(dispatch_get_main_queue(), ^{
        if (status.item) [NSStatusBar.systemStatusBar removeStatusItem:status.item];
        status = nil;
    });
}
