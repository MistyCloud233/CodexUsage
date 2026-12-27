#import <Cocoa/Cocoa.h>

extern void cuShowDashboard(void);
extern void cuQuit(void);

// Keep the menu bar footprint fixed even when the counter changes units.
static NSImage *usageIcon(NSString *value) {
    const CGFloat side = 18;
    NSFont *font = [NSFont fontWithName:@"DINAlternate-Bold" size:8] ?:
        [NSFont monospacedDigitSystemFontOfSize:8 weight:NSFontWeightSemibold];
    NSDictionary *style = @{NSFontAttributeName: font, NSForegroundColorAttributeName: NSColor.blackColor};
    CGFloat width = [value sizeWithAttributes:style].width;
    NSImage *icon = [NSImage imageWithSize:NSMakeSize(side, side) flipped:NO drawingHandler:^BOOL(NSRect rect) {
        // Center short values and fit just the width of longer ones, such as 508.7M.
        [NSGraphicsContext saveGraphicsState];
        NSAffineTransform *text = [NSAffineTransform transform];
        [text translateXBy:MAX(0, (side - width) / 2) yBy:side - 6.5 + font.descender];
        if (width > side) [text scaleXBy:side / width yBy:1];
        [text concat];
        [value drawAtPoint:NSZeroPoint withAttributes:style];
        [NSGraphicsContext restoreGraphicsState];

        [NSColor.blackColor setFill];
        for (int i = 0; i < 3; i++) {
            NSRect bar = NSMakeRect(i * 6.5, 0, 5, 5.5 + i * 2);
            [[NSBezierPath bezierPathWithRoundedRect:bar xRadius:1.25 yRadius:1.25] fill];
        }
        return YES;
    }];
    icon.template = YES;
    return icon;
}

@interface CUStatus : NSObject
@property(nonatomic,strong) NSStatusItem *item;
@property(nonatomic,strong) NSTextField *number;
@property(nonatomic,copy) NSString *brief;
@end
@implementation CUStatus
- (void)open:(id)sender { cuShowDashboard(); }
- (void)quit:(id)sender { cuQuit(); }
- (void)install {
    self.item = [NSStatusBar.systemStatusBar statusItemWithLength:NSSquareStatusItemLength];
    NSStatusBarButton *button = self.item.button;
    button.imagePosition = NSImageOnly;
    button.image = usageIcon(@"—");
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
            if (![status.brief isEqualToString:shortText]) {
                status.brief = shortText;
                button.image = usageIcon(shortText);
            }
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
