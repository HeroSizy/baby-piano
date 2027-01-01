## [0.5.0] - 2026-12-04

### Breaking changes

- A desktop window's default title bar now blends with the app instead of showing the system's opaque strip (#2852 by @houko): an app that wants the previous title bar calls

  ```go
  desktop.SetTitleBar(cx, desktop.TitleBarSystem, 0)
  ```
- Name a `chat.Composer`'s editor and suggestion list after its `TestID`, as `TestID-input` and `TestID-suggestions`, so two composers' editors differ; tests that find a composer with a `TestID` by `id:composer` find it by `id:<TestID>-input` instead (#2971 by @houko).
- `core.SuggestOptions` takes its triggers in `Triggers`, each a `core.SuggestTrigger` with the `Text`, `AllowSpaces` and `AllowedPrefixes` the options had (#3121 by @houko): replace `core.SuggestOptions{Trigger: "#", AllowSpaces: true}` with

  ```go
  core.SuggestOptions{Triggers: []core.SuggestTrigger{{Text: "#", AllowSpaces: true}}}
  ```
- `core.Style.FlexShrink` is a `core.FlexShrink` instead of a `float32`, and a box that grows, `core.Scroll`, `core.List` and the boxes around them now shrink by default: write `FlexShrink: core.NoShrink` for `FlexShrink: 0` where such a box must keep its size, `FlexShrink: core.Shrink(n)` for any other factor, and drop `FlexShrink: 1` beside `FlexGrow: 1`.
- In a `base/diff` `DiffView` with `Patch`, `Annotation.Line`, `Line.Line` and `LineRange`'s `Start` and `End` are lines of the file named by their new `File` field, as its numbers show them less one: `Annotation.Line` and `LineRange` were indices into every file's shown lines, and `Line.Line` from `OnLineNumberPress` an index into its file's shown lines, so `@@ -10` gave 0 for its first line where it now gives 9 (#3022 by @houko): give each annotation its file's path and that file's line, such as `diff.Annotation{ID: id, File: "b.go", Side: diff.New, Line: 0}` for b.go's line 1, and read `File` with the line in `OnLineNumberPress`, `OnLineSelectionChange`, `RenderAddAnnotation` and `Ref.SelectedLines`; `OldValue` and `NewValue` views leave `File` empty and count as before.
- `nsgo mcp` reserves the tool names `record` and `export`, so `automation.Register` now refuses an app-defined tool by either name (#3078 by @houko): rename such a tool.
- Remove `tsx.Limits.Stack` and the `stack` key of `-limits`, as TSX's native engine bounds every call at 4,096 frames: delete the field and the key; a recursion past that depth still throws a catchable `RangeError`.
- Move formulas out of NSGo into [NSGo Formula](https://github.com/nsgo-dev/nsgo-formula): `base/formula` and `tsx/formula` are gone, and TSX imports `Formula` from `nsgo-formula` rather than `nsgo/base`. Add the module with `go get github.com/nsgo-dev/nsgo-formula`, import `formula "github.com/nsgo-dev/nsgo-formula"` in place of `github.com/nsgo-dev/nsgo/base/formula` and `_ "github.com/nsgo-dev/nsgo-formula/tsx"` in place of `github.com/nsgo-dev/nsgo/tsx/formula`, and in TSX

  ```tsx
  import { Formula } from "nsgo-formula";
  ```

  A sandbox imports it once `Sandbox.Modules` lists `"nsgo-formula"`.
- Take back what the 0.4.1 nightlies added to `base` and `core` only for libraries wrapping `base`, restoring v0.4.0's API, so apps on v0.4.0 change nothing (#3148 by @oneo-me): `base.Hooks` and the `Ref`s it came with; parts the app places (`Parts`, `CollapsibleTrigger`, `CollapsiblePanel`, `ProgressTrack`, `AvatarImage`, `PaginationControl`, `ScrollbarThumb`, `CalendarGrid`, `CalendarCell`, `TimeFieldSegment`, `DatePickerInput`, `SelectTrigger`, `SelectList`, `ResizablePanel` and `ResizableHandle` as children, and the rest); part refs and hooks on `Checkbox`, `Switch` and `Slider`; `core.Input`'s `ClassFunc`, `PartStates` and `OnKeyDown`, and `PartStates` on `core.Text`, `core.Image` and `core.Scroll` with `core.Scroll.ClassFunc`; the exported `RovingGroup`, `ListNav`, `Typeahead`, `PopupState`, `PopupStack`, `CarouselState`, `core.Ref.ListShownRows` and `ActivationReason`; `DateField` and the interactive `Table` (`Mode`, `RevealRow`, `TableRowHeader`); and the options no NSGo component used, such as `KeepMounted`, `PopupRef`, `Modality`, `Anchor`, `Multiple` on `Select`, `Autocomplete`, `CursorApart`, `SlidesPerPage`, `OnResizing`, `SwipeDirections` and `MinStepsBetweenThumbs`. An app built on a nightly goes back to v0.4.0's forms:
  - `base.SliderValue` is `base.SingleValue(v)` or `base.RangeValue(a, b)` again, read with `.End` and `.Start`, and each thumb's ref, label and test ID are `ThumbRef`, `StartThumbRef`, `StartLabel`, `ThumbTestID` and `StartThumbTestID`.
  - `base.TimeField` holds a `base.TimeOfDay`, not a pointer, and the segment looks are `base.TimeField`'s and `base.DatePicker`'s own fields again, not a `SegmentLook`.
  - `base.Collapsible` takes its `Content` and `Reveal` again, with its trigger among its children, and `AccordionPanel.Reveal` is a `func() bool`.
  - `OnChange` of `base.Accordion` drops the press, `OnChange` of `base.Select` and `base.Combobox` takes the value (`*string`, `[]string`), `List.OnSelectionChange` takes the `Selection` alone, as `ui.List`'s does, and the popups' `OnCancel` takes no `Reason`.
  - `base.Popover`'s and `base.HoverCard`'s `OnPosition` take a `core.OverlayPosition`, `base.Tooltip.Disabled` is a `bool`, and `base.TableRow` is a `base.TablePart` again.
- Skip hidden resources and reject symlinks and likely credentials in packages (#2720 by @J4ck1e2000): remove symlinks and secrets from packaged directories, and list exact safe exceptions under `build.allow_resources`.
- Make formulas and diagrams `TextView` plugins: `RenderMath`, `RenderDiagram`, `IsDiagram`, `NoMathBlockScrollbar` and `NoDiagramBlockScrollbar` are gone, and display formulas and diagrams share `PartDrawing` and `PartDrawingScroll` in place of `PartMathBlockScroll`, `PartDiagramBlock` and `PartDiagramBlockScroll`, `PartMathBlock` styling only a formula's TeX. Replace `RenderMath: formula.RenderMath, RenderDiagram: diagram.RenderDiagram` with

  ```go
  Plugins: []textview.Plugin{formula.Plugin(), diagram.Plugin()}
  ```

  a custom `RenderMath` or `RenderDiagram` function with `textview.Plugin{RenderMath: f}` or `textview.Plugin{CodeLanguage: "mermaid", RenderCode: f}`, `NoMathBlockScrollbar` and `NoDiagramBlockScrollbar` with `NoDrawingScrollbar`, and in TSX `renderMath={f}` and `renderDiagram={f}` with `plugins={[{ renderMath: f }, { codeLanguage: "mermaid", renderCode: f }]}`.
- Move Mermaid diagrams out of NSGo into [NSGo Diagram](https://github.com/nsgo-dev/nsgo-diagram): `base/diagram` and `tsx/diagram` are gone, and TSX imports `Diagram` from `nsgo-diagram` rather than `nsgo/base` (#3056). Add the module with `go get github.com/nsgo-dev/nsgo-diagram`, import `diagram "github.com/nsgo-dev/nsgo-diagram"` in place of `github.com/nsgo-dev/nsgo/base/diagram` and `_ "github.com/nsgo-dev/nsgo-diagram/tsx"` in place of `github.com/nsgo-dev/nsgo/tsx/diagram`, and in TSX

  ```tsx
  import { Diagram } from "nsgo-diagram";
  ```

  A sandbox imports it once `Sandbox.Modules` lists `"nsgo-diagram"`.
- `ui.Command.Empty` is a `core.Node` that takes the no-match message's place, and the message's words moved to `EmptyText` (#3024): replace `Empty: "Nothing found"` with `EmptyText: "Nothing found"`.

### Highlights

- Build WeChat and Douyin mini games: new `minigame_wechat` and `minigame_douyin` targets paint every view onto the game's screen, with sound, shaders, networking, the keyboard, subpackages and `nsgo publish miniprogram`.
- TSX apps run on moejs instead of goja, two to seven times as fast with far fewer allocations.
- An agent driving an app through `nsgo mcp` can record its steps and export them as an `nsgotest` test.
- Desktop apps can drag files out to Finder, Explorer and Linux file managers, put files on the clipboard, open windows maximized or with a hidden title bar, and restore the main window's saved frame without a jump.
- Formulas and Mermaid diagrams moved into their own modules, NSGo Formula and NSGo Diagram, and the APIs added to `base` only for wrapping libraries were taken back: see Breaking changes for how to update.

### Features

- Build WeChat and Douyin mini games with the `minigame_wechat` and `minigame_douyin` targets, which paint every view onto the game's screen canvas (group opacity and blending, tinted and rounded images, spread shadows) and recognize touches in Go (taps, presses, scrolling, pull to refresh), with `nsgo.yaml`'s `minigame.orientation`, `minigame.appid` and `minigame.ios_high_performance` (Refs #2671).
- Run TSX apps on moejs instead of goja, which runs their JavaScript two to seven times as fast with far fewer allocations, and makes `tsx.Limits.Memory` bound what a sandboxed package keeps, objects and closures included; a built-in that knows its size, such as `new ArrayBuffer`, throws a catchable `RangeError` past the budget, and a budget cut drops the promise reactions queued in its slice.
- Record an agent's `nsgo mcp` steps as an `nsgotest` test: each step answers its Go line, `view:` refs become stable selectors, and `export` writes a `_test.go` file, starting the app at the main window's size and in the locale it ran in and advancing the clock between steps by as long as the live app ran, that `go tool nsgo test` replays headless (#3078 by @houko).
- Drag files out of the app to Finder, Explorer, a Linux file manager or another app with `core.View.Desktop.DragFiles`, learn whether they were copied, moved or linked through `OnDragFilesEnd`, and test it with `nsgotest`'s `DragFilesOut` (#2829 by @houko).
- `Env.Battery` and `Scope.OnBatteryChange` report the device's charge and charging state on macOS, iOS, watchOS, Windows, Linux and Android, and on the web where the browser exposes it (#2891 by @Laotree).
- `core.CameraPreview` shows a camera's live picture inside the app's own view on macOS, mirrored and fitted as asked and clipped to its corners for a round camera bubble, `Env.Cameras` lists the cameras it can show as they come and go, and `Env.CanPreviewCamera` says where it shows one; it asks for the camera permission and reports a refusal through `OnError` (#2864 by @houko).
- Support ordered multi-stroke keyboard shortcuts in `core.Scope.OnKey`, `OnKeyWith`, `OnKeySequence` and `OnKeySequenceWith`, with `core.KeySequenceTimeout` expiry, cancellation, conflict resolution and owner-lifecycle cleanup across all backends (#2930 by @houko).

### Bug fixes

- Start published web apps with dozens of resources, which showed a blank page because the loader put `nsgo.json` and the resource map in the Go environment, over the 8 KiB `wasm_exec.js` allows (#2894 by @houko).
- Go back on one Escape typed in a focused text field that does not take the key itself on macOS, Windows and the web, as on Linux and in headless tests, so a dialog with a field closes on the first Escape (#3120 by @houko).
- Prepare and measure text on macOS, iOS, tvOS and watchOS with fewer allocations and no reflection, so a table redrawn every frame lays out its cells about a fifth faster (#2939 by @Heyana).
- Scroll 40 points a mouse wheel line on macOS, as Safari and Chrome do, instead of 10, so a `Scroll` or `List` no longer crawls under a notched mouse wheel and moves as far as an `OnWheel` view does (#3038 by @houko).
- Ease mouse-wheel notches in Windows scroll views instead of jumping a notch at a time (#3003 by @XiaoMengXinX).
- Draw on the headless software GPU (`gpu.NewSoftwareRenderer`, `nsgotest`) on every core and without re-reading shader constants per fragment, so a lit 3D scene renders about seven times faster on a 12-core machine, with the same pixels (#3067 by @houko).

### Security

- Seed `crypto/rand` in mini programs from the host's secure `getRandomValues` into ChaCha20 instead of serving `Math.random`, falling back to weak entropy, with `Env.HasSecureRandom` false, on Alipay, in Douyin's sandbox and on a Douyin base library before 2.87.0 (#3061).

<details>
<summary>More changes</summary>

#### Features

- Preview back on Android through an app's own page layers with `Scope.OnBackPressWith` and `BackOptions`, and leave back to the system, with its preview of leaving the app, when no handler takes it (#2608).
- Add the `apple` package for apps calling Apple frameworks NSGo does not wrap: GC-safe Objective-C blocks (`NewBlock`, `NewBlockWithCleanup`), `OnMain` and `WithAutoreleasePool`, the backends' own implementations, on macOS, iOS, tvOS and watchOS (#2828 by @houko).
- Import VideoToolbox's NV12 and P010 frames as GPU textures without copying on macOS and iOS through `gpu.ExternalIOSurface`, which takes an IOSurface or a `CVPixelBuffer` (#2740 by @oneo-me).
- Give `ui.Badge` a `TestID` that names its capsule for tests and a `Style` merged over its own, colors included (#3025 by @houko).
- Add `Drawing.SetTextRendering(core.TextRenderingGeometricPrecision)` and TSX's `ctx.textRendering = "geometricPrecision"`, which place canvas text off the pixel grid so moving text glides and its fill stays on its stroke (#2953 by @oneo-me).
- Give `chat.Composer` its editor's `Ref`, `OnFocus`, `OnBlur`, `OnSelectionChange` and `OnCaretMove`, so an app can focus it and follow its caret (#2971 by @houko).
- Open and close a chat transcript's find bar from an app's own button or menu with `ConversationState.OpenSearch` and `CloseSearch`, which give the focus back as Mod+F and Escape do (#2974 by @houko).
- Sign a `chat.Turn`'s prompt and response with an avatar and a name through `User` and `Agent` (`chat.Author`), and stream the gallery's Conversation reply with its characters fading in.
- Put files on the clipboard on macOS, Windows and Linux with `core.Scope.WriteClipboardFiles`, so pasting into Finder, Explorer or a Linux file manager copies them, `ReadClipboardFiles` reads them back and `nsgotest` records them in `App.ClipboardFiles` (#2867 by @houko).
- Add `PasteBehavior` to `chat.Composer`, so `core.PasteReport` keeps a paste out of the draft for `OnPaste` to handle, such as attaching a large paste as a file (#3028 by @houko).
- Follow several triggers in one `core.Suggest`, each with its own rules, the one that opened in `Trigger`, and one `AtStart` only where it starts the text (#3121 by @houko).
- Give `chat.Composer` `Triggers` beside `Suggest`'s `@`, such as commands after `/` at the draft's start, skills after `$` and issues after `#`, each with its own rows, label and `OnAccept` (#3121 by @houko).
- Hear a `base.SuggestList`'s or `ui.SuggestList`'s accepted row with `OnAccept`, which returns the text it inserts, `""` for none, and name the list by trigger with `LabelFunc` (#2972 by @houko).
- Load older turns into a `chat.Conversation` or `chat.FloatingConversation` with `OnLoadMoreAtStart` and `LoadMoreAtStartThreshold`, keep the turn being read in place as they arrive with `core.Scroll`'s new `AnchorContent`, which both transcripts set, and stop following the end before revealing a turn with `ConversationState.StopFollowing` (#2973 by @houko).
- Read the time since the user's last input in any app with `desktop.IdleTime` and `desktop.CanReadIdleTime`, and hear them go idle and come back with `desktop.WatchIdle`, on macOS, Windows, and Linux under GNOME, X11 or KDE Plasma; `nsgotest.App.SetIdleTime` drives it in tests and `core.AccessIdleTime` gates it (#2977 by @houko).
- `desktop.WindowOptions.Maximized` and `nsgo.WindowMaximized()` open a window maximized, zoomed on macOS, without showing it at its size first, and `desktop.SetMaximized` sets the state instead of toggling it (#2816 by @houko).
- `desktop.WindowOptions.TitleBar` and `TitleBarHeight` and `nsgo.WindowTitleBar` open a window with a hidden title bar on macOS, Windows and Linux without showing the system's first, and `desktop.TitleBar` reads the bar's height from the content's first mount and the controls' area from the first frame the window shows (#2851 by @houko).
- Hold review comments per file in one multi-file `base/diff` patch view: annotations stay on their file's line as other files and hunks change and hide with a collapsed file, and lines selected on the numbers stay within one file (#3022 by @houko).
- `core.NewDrawing` records a drawing that measures its text with a given engine, and `Drawing.WrapText`, `FillTextBox` and `StrokeTextBox` wrap and align text at a width (#2741).
- Add reactive `LanguageFunc` to `base/editor.Editor` and `base/diff.DiffView`, and reactive `UnifiedFunc` to `base/diff.DiffView` and `ui/diff.View` (#2911 by @houko).
- Show a language server's inlay hints in `base/editor` and `ui/editor` with `Decoration.Inlay` and `InlaySide`: text at a position that takes its width, so the text after it moves, wraps and scrolls with it, while carets, presses, selections, copies and positions see only the document's text, and the hints follow their places through edits; `Styles.Inlay` styles them, in `ui` as muted text a point smaller on a faint rounded box (#3133 by @luckbyte).
- `Env.Network` follows connectivity on HarmonyOS, in mini programs and in mini games, where cellular types report as expensive (#3033 by @Laotree).
- Keep a window or panel out of screenshots, screen recordings and screen sharing on macOS and Windows 10 version 2004 and later with `ExcludeFromCapture` in `desktop.WindowOptions` and `desktop.PanelOptions`, `nsgo.WindowExcludedFromCapture` for the main window, `desktop.SetWindowExcludedFromCapture` and `desktop.CanExcludeWindowsFromCapture` (#2826 by @houko).
- Stop a test run at its first failing test with `nsgo test -failfast` (#2900 by @Laotree).
- `GPUReadPixels` reads a GPU view's pixels from a capture of its window under `nsgo test -target` (#2760 by @oneo-me).
- `i18n.RegionalOf`, `DatePattern`, `FormatDateToParts`, `MonthNames`, `WeekdayNames` and `DayPeriods` read a locale's first day of the week, date patterns, typed date parts and names of months, weekdays and day periods by its string (#2959 by @oneo-me).
- Draw `TrayOptions.View` into the tray icon on Linux, at the StatusNotifierItem icon sizes, updating it as the view changes (#2868).
- Open the main window at a frame the app keeps in its storage with `desktop.SetMainWindowFrame`, called in the app function before `nsgo.SetMainView`, so a restored window no longer shows at `WindowSize` and then jumps (#2981 by @houko).
- `nsgotest.Locale` starts a test's app in a locale, keeping the rest of its default environment (#3078 by @houko).
- List microphones on macOS with `microphone.Devices`, hear them connect, disconnect and change default with `WatchDevices`, and record from a chosen one with `RecordOptions.Device` or `CaptureFrom` while the system's default stays as it is, tested with `nsgotest.Microphone`'s `Devices` and `SetDevices` (#2865 by @houko).
- Play sounds, players and `audio.NewOutput` in WeChat and Douyin mini games through the host's WebAudioContext and InnerAudioContext, with no gesture to unlock them (Refs #2671).
- Add `examples/minigame`, Catch the Star, the smallest mini game to build for WeChat and Douyin and try on a phone.
- Draw shader views, shader effects, canvas shaders and `gpu.View` in mini games through the screen's WebGL 2 context, built with the shader compilers only when the game compiles shaders or links `gpu`, with `Env.SupportsGPU()` true where WebGL 2 exists (Fixes #3073).
- Reach WeChat's and Douyin's mini program and mini game host APIs with package `miniprogram`: launch options and `OnShow`, share cards and the share menu, group share tickets, hosted data and a friend ranking drawn by an open data context (`minigame.friend_ranking`) and shown through `miniprogram.RankingImage`, rewarded, interstitial and banner ads, virtual payments, subscribe messages and the game club button, each gated by `Env.HasMiniProgramAPI` (Fixes #2672).
- Tell whether an app runs as a mini game or a mini program, and on which platform, with `miniprogram.Current()`, for leaving out what a platform's review refuses, such as external links, without NSGo's internal build tags (#2672).
- Mini games type into text fields through the platform's keyboard (`wx.showKeyboard`, `tt.showKeyboard`), which follows the field's value, length limit, return key and submit behavior and closes as the field blurs, draw a caret in the focused field, and load app fonts (`nsgo.Fonts`, `Scope.RegisterFont`) with the game's `loadFont` (Refs #2671).
- Run `net/http`, `fetch` and `WebSocket` in WeChat and Douyin mini games over the platform's `request` and `connectSocket`, with a domain missing from the allow-list reported as the platform's error (Refs #2671).
- Move a mini game's resources out of its 4 MB main package with `nsgo.yaml`'s `minigame.subpackages`: `build` lays them out in subpackages, declares them in `game.json` (`subPackages` on Douyin), and checks the sizes after the layout, naming the biggest resources when the main package is too large; preloaded subpackages load before the game starts behind a progress bar, and the others the first time the game reads one of their files (Refs #2671).
- Add `minigame.webgl` to `nsgo.yaml`: `false` keeps a mini game's 2D screen and leaves the shader compilers out whatever packages it links, so a game that needs WeChat's iOS high-performance mode but draws no shader no longer draws through WebGL 2, and `true` takes WebGL 2 without a shader (Fixes #3119 by @houko).
- Add `Env.HasSecureRandom`, false only in a mini program or mini game on a host without a secure random source, such as Douyin mini games, whose API documents none, where `crypto/rand` is seeded from weak entropy (#3061).
- Add a daily Nightly workflow (`.github/workflows/nightly.yml`) that publishes a `vX.Y.(Z+1)-nightly.YYYYMMDD` prerelease with prebuilt `nsgo` archives from `main` at 00:00 UTC when new commits have landed.
- Add `nsgotest.ProcessMemory`, which reads the process's memory in tests: its physical footprint on Apple platforms, resident set on Linux and Android, and working set on Windows (#3074 by @oneo-me).
- Record in `nsgotest` the scrolls an app asks a scroll view for, to a point or by a distance and whether animated, in `View.Scrolls`, as `WebCommands` and `Seeks` record what a web view and a video were asked (#2643 by @iFwu).
- Frost the desktop and the windows behind a transparent panel or window on macOS through a view whose backdrop blur names an `IOS.BackdropMaterial`, within the view's corner radius and with nothing drawn outside it, as a recorder's controls or a launcher's card do (#2862 by @houko).
- Measure a `core.Path`, find the point and direction at a length along it, trim it to a part and read its segments, to draw paths on, move along them and morph between them (#2794 by @oneo-me).
- Add `core.Persisted.GetUntracked`, which reads the value without subscribing the running computation, as `Signal` and `Memo` do (#2979 by @houko).
- List pinned packaging downloads with `nsgo fetch -target` for offline caches seeded through `NSGO_DOWNLOADS_DIR` (#2860 by @J4ck1e2000, reported in #2815 by @houko).
- Support Google Play staged rollouts and localized release notes in the bundle's release edit (#2709 by @J4ck1e2000).
- Let a popover's trigger be disabled, still showing its tooltip, and add `OnPress` to `base.Popover` and `ui.Popover`, which runs before a press opens the popover and keeps it closed by returning false (#3122 by @houko).
- Measure cold startup with `core.ProcessStart()` and pin the launch time in tests with `nsgotest.PinProcessStart` (#2705 by @J4ck1e2000).
- Add `nsgo publish miniprogram`, which previews or uploads a built WeChat or Douyin mini game or mini program through `miniprogram-ci`, WeChat DevTools, `tmg` or `tma`, with a `-check` preflight that names the address a WeChat upload key's IP allowlist needs, a timeout on each step and keys redacted from errors (#2723 by @houko).
- Add `base.Rating`, the unstyled rating under `ui.Rating`, with half stars, a preview under the pointer, a press on the score that clears it unless `NoClear` is set, and a read-only form that assistive technology reads as an image named by its score (#3015 by @oneo-me).
- Move between a `base.Accordion`'s triggers with Up, Down, Home and End (#2956 by @oneo-me), page a `base.Slider` with Shift and an arrow (#3015 by @oneo-me), end a `base.Scrollbar`'s or a `base.ResizablePanelGroup`'s drag where it began with Escape (#2987 by @oneo-me), load more of a `base.List` as its keys reach the last row (#3092 by @oneo-me), and tell screen readers how many items of a `base.Combobox` match what was typed (#3041 by @oneo-me).
- Add `core.RoleTreeGrid`, `core.RoleRowHeader` and `View.AccessibilityPosition`, a row's index and its table's row count and an item's place among its siblings, for screen readers on the web, macOS, Windows and Linux, and `Scope.Spare` for what a `core.List` cell's row registered outside it (#3046 by @oneo-me).
- Give `core.View` and `core.Overlay` `DescribedBy`, and `core.Overlay` the focus and keys a `core.View` takes, its description and hidden state, `AnchorFunc`, `AlignOffset` and `Centered`, and report its anchor's box and its going out of sight in `OverlayPosition` (#3093 by @oneo-me).
- Add `mobile.SavePhoto` to save images to Photos on iOS with add-only authorization and to MediaStore on Android (#2765 by @XiaoMengXinX).
- Add `apple.share_open_app`, which has the iOS share extension open the app at `<first url_scheme>://nsgo-share` once a share is saved instead of saying to open it, falling back to the confirmation if the app does not open; it calls `UIApplication` from the extension, an App Review risk the app opts into (#2921 by @houko).
- Let any package draw a code language in `TextView` with a `textview.Plugin`'s `CodeLanguage` and `RenderCode`, copied as its fenced source, shown as code while it streams in and fitted to `textview.BlockWidth`.
- Report whether a tray icon can be seen through `Tray.Visible`, tracked, which macOS turns false while its menu bar has no room for the icon, as behind a MacBook's notch, Linux while no StatusNotifierWatcher took it and Windows before Explorer has a notification area, and `nsgotest` `SetTrayVisible` to test an app's fallback (#2863 by @houko).
- Let a package prefix its types' TSX declarations with `tsx.TypePrefix`, an option of `tsx.Register`, as `TypePrefix("Chip")` declares `chips.Size` as `ChipSize` (#3056).
- Give `ui.Command`, and so `ui.CommandDialog`, `Header`, `Footer`, `SearchSuffix`, `RenderItem` and `RenderGroup` as `base.Command` has them, and export its default row as `ui.CommandRow` for a `RenderItem` to wrap (#3024).
- `nsgo init` takes the template as its first of two arguments, such as `nsgo init tsx hello`, and a name that is neither built in nor a module path, such as `platformer2d`, creates the app from NSGo Game's template of that name (#2756 by @houko).
- Show `launch_screen` on the web while the WebAssembly loads: its background from the first paint instead of a white page, its image or the app's icon and name, and a download bar in the new `launch_screen.progress` color, fading out once the app draws (#2901 by @houko).
- `desktop.Window.NativeHandle`, and `desktop.NativeWindow` for the window a view is in, return a window's or panel's identity on its platform for system APIs NSGo does not wrap, such as capture filters: the `CGWindowID` and `NSWindow` on macOS, the `HWND` on Windows and the XID on X11 (#2827).
- Blend the default desktop title bar with the app: it takes the opaque color along the top of the content and a title that reads on it, through a transparent title bar on macOS, the caption color on Windows 11 with the closest light or dark caption on Windows 10, and GTK's header bar on Linux, following the content and the appearance as they change, with `desktop.TitleBarSystem` for the system's opaque title bar and `nsgotest.App.WindowBackground` for the color in tests (#2852 by @houko).
- Shrink a box that grows by default, as well as `core.Scroll`, `core.List` and the boxes around them that set no size on their scroll axis, so a list or scroll view scrolls however deep it sits, and make `Style.FlexShrink` a `core.FlexShrink` set with `core.Shrink(n)` or `core.NoShrink`.
- Build NSGo with Go 1.27.4 or later: an app that declares it selects it through `GOTOOLCHAIN` unless that names a fixed toolchain, and an app whose `go.mod` names an older Go raises it once with `go get` or `go mod tidy` (#3006 by @Laotree).
- Lay out iOS screens with navigation bars with less main-thread work, restyling and measuring a bar only when its header changes and laying out the next screen's bar before it is pushed (#2747, #2780 by @Heyana).
- Run route, modal and style transitions on macOS and iOS at up to the screen's highest refresh rate, such as ProMotion's 120 Hz, and include the worst frame time as `max` in `nsgo test -fps` output (#2716 by @Heyana).
- `nsgo dev` no longer rebuilds and restarts the app when only a `_test.go` file changes (#3078 by @houko).
- Warn in `nsgo build` and `nsgo check` for a mini program whose app compiles shaders or links `gpu`, which mini programs cannot draw (#3073).
- Warn in `nsgo build` for a WeChat mini game that draws with WebGL 2 without `minigame.ios_high_performance`, as WeChat on iOS has WebGL 2 only in its high-performance modes (#3073).
- The share item in a WeChat or Douyin mini program's or mini game's menu stays as the platform has it until the app calls `miniprogram.ShowShareMenu` or `miniprogram.OnShareRequest`: where the platform leaves it off (WeChat, and Douyin's mini programs below base library 2.91.0) existing apps keep it off, Douyin's mini programs answer no card of their own until the app sets one so the platform's card stays, and the card `OnShareRequest` sets is shared once the app asks (#2672).
- `nsgo build -target minigame_wechat` warns when the game has no AppID (#3114 by @houko): WeChat's developer tool refuses to open a mini game with `touristappid`, so the warning says to set `minigame.appid.wechat` to the game's AppID or a test account's from the sandbox.
- Name the package and call that put a mini game on WebGL 2 in `nsgo build`, with `minigame.webgl: false` as the way out, and drop the iOS WebGL 2 warning for a game that sets it (#3119 by @houko).
- Blend a view's `IOS.BackdropMaterial` behind the window in a transparent window or panel on macOS, so it shows the blurred desktop rather than the app's own drawing behind it; give a view over the app's drawing a blur by its radius alone to keep blurring that drawing (#2862 by @houko).
- Have a controlled `base.Slider` follow `Value` during a drag, so a value the app holds back or rewrites shows at once (#3015 by @oneo-me).
- Have screen readers hear a `base.Calendar`'s days, weekdays and months in the user's language, put its Tab stop on the first day that can be picked when no day is selected and today is not shown, and swap a range's ends when its end is picked before its start (#2994 by @oneo-me).
- Draw NSGo's own overlay scroll bars on the web, as on macOS and Windows, instead of the browser's: they show while the user scrolls a scroll view or multiline input or moves the mouse along its edge, fade when it rests, and drag by the thumb as on macOS.
- `nsgo check` and every build report a `launch_screen` image that does not exist (#2901 by @houko).

#### Bug fixes

- Open menus at their translated triggers and close them when the same trigger is pressed again (#3002 by @XiaoMengXinX).
- Keep short sounds from blocking the main thread on macOS and iOS, and stop remaking every pixel image a canvas draws each frame there once it draws more than eight (#2743 by @oneo-me).
- Keep canvases drawn at the same time on macOS and iOS, such as concurrent `nsgotest.Render` calls, from taking each other's colors, clips and marks, with or without shadows (#3031, #3036 by @oneo-me).
- Keep the empty line between two paragraphs on macOS and iOS when the first one ends in punctuation CoreText hangs past the line's edge, such as a CJK full stop in a paragraph that just fits its width (#2605 by @iFwu).
- Reuse the crop of a sprite-sheet frame drawn again on macOS and iOS instead of making a new image at every draw, and keep up to 16 tints of a small image so effects drawn in many colors no longer re-tint it at every draw (#2814 by @houko).
- Restore and immediately follow the user's per-app language when clearing an in-app language override on iOS and macOS, without replacing a newer Settings choice (#2711 by @houko).
- Stop `nsgotest.Render` crashing or drawing the wrong color when one image is drawn in several tints on macOS, release the tints and atlas tiles a render caches, and keep a few tints per image so a sprite drawn in alternating colors no longer re-tints its bitmap at every draw (#2807 by @houko).
- Match bare selector names such as `live` and `state` as test IDs, labels or text in `nsgotest` (#2751 by @J4ck1e2000).
- Close the software keyboard when switching away from a focused field in `ui.TabShell` (#2713 by @J4ck1e2000).
- Stop headless test steps from hanging on continuous posts and log the busiest poster's call site (#2763 by @J4ck1e2000).
- Tint images and read and write canvas pixels in WeChat DevTools' mini game simulator, whose ImageData comes from another realm and stopped the game with a CopyBytesToGo panic (#3151 by @houko).
- Skip translation coverage warnings for inaccessible `internal` catalogs and reject their override keys before generating Go (#2965 by @J4ck1e2000, reported in #2932 by @houko).
- Stop Escape in a chat find bar from focusing where an earlier Mod+F found the focus after the search was closed through `Search().Close` (#2974 by @houko).
- Write numbers in each language's own digits and symbols again, by CLDR 48: Arabic-Indic digits and the Arabic sign mark in Egyptian and Saudi Arabic, Persian digits, Swedish's `−` and the percent patterns and grouping each locale has, which v0.4.0 had replaced with Latin digits and ASCII signs (#2949 by @oneo-me).
- Close a window on macOS that closes itself while it is key, such as from an `OnKey("escape", ...)` handler calling `desktop.CloseWindow`, instead of leaving it on screen for good, and apply batches queued while a batch applies on macOS, Windows and Linux rather than leaving them waiting (#2767 by @oneo-me, reported in #2746 by @jiaz).
- `desktop.Maximized` reads true from the first frame of a window opened maximized, instead of false until the platform's first report (#2816 by @houko).
- Track arcs, ellipses and round rectangles a canvas draws without allocating, so a canvas redrawn every frame with many shapes no longer keeps the garbage collector busy (#2838 by @houko).
- Place `FillText` and `StrokeText` aligned with `TextAlignRight` by their right end, as `TextAlignEnd` and `FillTextBox` do (#2766 by @oneo-me).
- Give each row a `core.Show`, `core.Dynamic` or `core.Group` renders inside a `ui.FormSection` a hairline of its own, and a branch that renders nothing none, so hidden conditional rows no longer double a line or draw one along the card's edge (#2975 by @houko).
- Show a `gpu.View`'s frames in a window the app opens, and in a desktop window that shows without the focus (#2760 by @oneo-me).
- Run `apple.OnMain` callbacks in headless macOS tests that opt in through `nsgotest.Main` or `nsgotest.MainFunc` (#2842 by @J4ck1e2000).
- Keep headless point presses from reaching controls behind a pointer-accepting overlay (#2710 by @J4ck1e2000).
- Deliver host events kept before the app listened in the order the host sent them across the names whose listeners were added in the same turn, instead of name by name (#3019 by @houko).
- Start weeks in China and the United Arab Emirates on Monday and in Iceland on Sunday, by CLDR 48's weekData, which now generates the first days and likely regions (#2959 by @oneo-me).
- Stop ghost icon buttons without an action from crashing on pointer or keyboard activation (#2978 by @J4ck1e2000).
- Fill a ghost `ui.IconButton` while `Selected` holds, as its doc says, with hover and press a step past that fill (#2976 by @houko).
- Skip canvas ellipses and arcs with negative radii without changing the path (#2847).
- Cancel in-flight local `file:` image reads when their context is cancelled, report progress across chunks, and avoid caching cancelled reads (#2793 by @jiaz).
- Write a `.gitignore` for `.nsgo/` and `dist/` with `nsgo init -template go` as with the TSX templates, and keep a `.gitignore` the directory already has instead of refusing it (#2830 by @houko).
- Keep `nsgo init`'s test independent of the count the app starts with, and say "Pressed 1 time" after one press (#3005 by @Laotree).
- Relabel an iOS screen's back button when the title of the screen below changes, as an app switching its language does, instead of leaving it bare (#2772).
- Decode `devicectl` device ECIDs as unsigned 64-bit integers so listing or targeting Apple devices succeeds when a paired device has an ECID above `math.MaxInt64` (#2800 by @Heyana).
- Release a screen's header symbol buttons on iOS when the screen is deleted (#2716 by @Heyana).
- Keep a scroll view following a non-animated `ScrollTo` past its end on iOS and tvOS while a layout animation shrinks it, such as a chat pinned to its last message as the software keyboard opens, instead of stopping at the end of the taller frame shown mid-animation (#2940 by @iFwu).
- Fall back to a sibling `.icns` or PNG app icon on macOS when Xcode's `actool` predates Icon Composer support (#2658 by @abenoharukas).
- Preserve the requested font size when reloading Fontconfig-scaled bitmap fonts (such as Noto Color Emoji) for Linux direct text rendering so emojis render at the layout size instead of their native strike size.
- Allow dragging the edges and corners of `TitleBarHidden` windows to resize them on Linux (#2801 by @jiaz).
- Keep visible trailing `core.List` cells bound during rapid animated `ScrollTo` commands instead of advancing `scrollTracker.offset` ahead of platform scroll reports (#2792 by @jiaz).
- Let normal maximizable windows enter native full screen in macOS apps hiding the Dock with `nsgo.HideDock()` or `desktop.SetDockVisible(cx, false)` (#2840 by @houko).
- Stop macOS apps re-rendering on every frame of a display brightness ramp and asking AVFoundation for the camera on every environment refresh: the camera is probed once and followed through device connect and disconnect notifications, display and backing-scale notifications arriving in one run loop turn refresh once, and a change of `HDRHeadroom` alone updates the environment at most four times a second, ending with the settled value (#2813 by @houko).
- Hide a `HideOnBlur` panel on macOS when the user clicks back into the app that was in front, such as its window or Finder's desktop (#2946 by @oneo-me).
- Report the initial updater state on standalone macOS apps at launch instead of waiting for the first update event (#2737 by @XiaoMengXinX).
- Show a text input's text at once as a scroll brings it into sight on macOS, instead of once the scroll rests.
- Keep a multiline `Input` on macOS on TextKit 2 while it scrolls, measures and places the input method's window, so its caret stays the font's height and a press below its last line keeps the caret where it lands (#2604 by @iFwu).
- Ask `OnQuitRequest` before closing a window that would end a macOS app (#2697).
- Capture the whole window in `nsgo test -target macos` screenshots when part of it is off its screen, as a window larger than the screen is on a 1024×768 CI runner, instead of leaving that part transparent (#2788).
- Enter every view under the pointer on `App.Hover` under `nsgo test -target macos`, not only the pressable ancestor, so a tooltip or hover handler on a view inside a button fires as it does in the app (#3039 by @houko).
- Keep macOS test panels with `HideOnBlur` open through desktop focus changes until the test calls `Surface.BlurWindow()` (#2928 by @J4ck1e2000).
- `nsgotest.Idiom` and `nsgotest.VerticalBarEdge` without `nsgotest.Environment` keep the headless default of `Env.CanRenderDrawings` (#3078 by @houko).
- Start mini games in WeChat DevTools' simulator, where `Go.run` refused the instance `WXWebAssembly` made in another realm (#3135 by @houko).
- Answer `Scope.ImageSize` and `Scope.PrefetchImage` in WeChat and Douyin mini games, which have no `getImageInfo`, by loading the image through `createImage` after its subpackage, and stop a mini program's `ImageSize` from panicking when the host fails it without a result (Refs #2671).
- Load a mini game's or mini program canvas's image that did not load again on a later draw after a backoff, and at once when the app asks for it through `Scope.ImageSize` or `Scope.PrefetchImage`, where it stayed failed (Refs #2671).
- Stop a mini game from freezing when a field is removed while the keyboard is open and the host answers `hideKeyboard` at once (Refs #2671).
- Keep a mini game's text field focused, with the keyboard's input reaching it, when the app moves the focus to it from another field in one update, where the closing of the first field's keyboard blurred it (Refs #2671).
- Take a mini game's AppID in `nsgo publish miniprogram` as `nsgo build` does: `minigame.appid`, then the built project's, then `miniprogram.appid` with a warning (Refs #2723).
- Start `nsgo test -env GOOS=js -env GOARCH=wasm` under a usual shell's environment, which Go's `wasm_exec.js` refused as longer than its limit.
- A WeChat or Douyin mini game built with shaders shows its friend ranking (`miniprogram.RankingImage`): the open data context's shared canvas is drawn as a WebGL texture rather than onto the offscreen canvas the game paints its other views on, which the platforms do not allow (Fixes #3107).
- `Scope.Secrets` in WeChat mini games uses WeChat's encrypted storage from base library 2.21.3, where it was always unavailable because mini games have no `wx.canIUse`.
- Draw a canvas that animates or is redrawn several times a second on a WeChat mini program straight onto a canvas node of its own instead of encoding a PNG picture each time it changes, keeping canvases drawn once or now and then, such as icons, as pictures, so a canvas redrawn every frame no longer plays as a slideshow, and warn a `game: true` app built for QQ, Alipay or Douyin mini programs, which still show canvases as pictures (#3118 by @houko).
- Read bundled files with `Scope.ReadAsset` in mini programs, which answered `ErrAssetsUnavailable` for every asset, from the package's `resources/` folder; a missing file answers `ErrAssetNotFound` (#3060 by @houko).
- Have \`nsgotest\` presses put the software keyboard away as \`KeyboardShouldPersistTaps\` says on iOS and Android, and say that a tap under \`KeyboardTapsNever\` still reaches what it lands on, as the platforms do (#2773).
- Name a `ui.Select` or `ui.Combobox` option's row by the option's `TestID` when it has one, so tests can press an option independent of its position; a select's other rows keep the field's `TestID`, `-` and their index (#3020).
- Start a canvas's rounded rectangle at its top edge on macOS, iOS and Linux, as on the other targets, so dashes start in the same place (#2794 by @oneo-me).
- Retry transient failures when downloading pinned packaging assets (#2860 by @J4ck1e2000, reported in #2815 by @houko).
- Report a pipeline `gpu.RenderPass.SetPipeline` refuses because its targets, formats, sample count or depth format do not fit the pass as an `ErrInvalidDescriptor` error through `ViewProps.OnError` and `SoftwareRenderer.LastError`, in release builds too, instead of only skipping its draws (#3086 by @houko).
- `desktop.MainWindow` and `desktop.CurrentWindow` now return the existing main window for `nsgo.Run(Root)` on Windows and Linux, whose close runs `OnClosing` and follows `desktop.SetShutdownMode`, so the app keeps running while other windows stay open or with `ShutdownOnExplicit` (#2841 by @J4ck1e2000).
- Preserve the platform's appearance and capabilities when a target test sets only `nsgotest.VerticalBarEdge` (#3088 by @J4ck1e2000).
- Make release Wasm and third-party notices reproducible across equivalent plain and Homebrew Go installations (#2856 by @J4ck1e2000, reported in #2809 by @houko).
- Restore Canvas drawings, including icons, and pixel-buffer images when a web app returns to the foreground (#2991 by @hanxi).
- Continue the gallery's WebAssembly download from the last received byte after a tab switch, a reload or a platform change, instead of downloading the file again (#2590 by @Laotree).
- Make `Scope.Disposed` safe to read from worker goroutines (#2897 by @J4ck1e2000).
- Fail a screenshot whose surface closes before or while it is taken with a closed surface error, instead of crashing the tests on macOS and Windows (#2964 by @J4ck1e2000).
- Leave presses on a faded scroll indicator to the content on macOS and the web, and narrow the strip along a scroll view's edge that takes the bar to a third of a short view on every desktop, so the lower half of an overflowing tab strip's buttons presses again (#3089 by @houko).
- Keep a Select’s placeholder and default accessible name in sync with the app’s language without losing focus or closing its list (#2980 by @J4ck1e2000).
- Run the named WGSL vertex, fragment, or compute function in GPU pipelines, with the selected compute function’s workgroup size (#3062 by @J4ck1e2000).
- Expose `ui.Sidebar`'s rows to assistive technology as a group of buttons rather than one button holding them all, which VoiceOver read as a single control.
- Keep `cx.Secrets()` working on the iOS, tvOS and watchOS simulators, whose builds the Keychain refused with OSStatus -34018 (#2968 by @oneo-me).
- Document that the software GPU (`gpu.SoftwareRenderer`, headless `GPUReadPixels`) is bit-exact only on one architecture, as fused multiply-add on arm64 and other FMA targets moves a few edge pixels by one level, so cross-architecture goldens need a per-channel tolerance (#3085 by @houko).
- Keep a `gpu.SoftwareRenderer` from holding on to every frame it renders, so a long offscreen render no longer grows memory with its frame count: `FrameCount` reads a counter, and `DebugEvents` keeps the last 4096 events (#3084 by @houko).
- Stop the dedicated headless browser when its test runner is killed (#3072 by @J4ck1e2000).
- Answer the permissions a test answers (`PermissionAnswers`, `NotificationAnswer`, `GrantPermission`) from `nsgotest`'s model under `nsgo test -target` too, with the notifications they allow, so a request no longer waits on the system's prompt on an unattended machine (#3090 by @houko).
- Scroll programs in a terminal's alternate screen or mouse mode, such as `less`, the way the platform scrolls instead of the opposite way (#2934 by @bypanghu).
- Remove `go test`'s work directory after a `nsgo test -failfast` run stops on a failure, and keep tests' `t.TempDir` in it, so its paths are about 26 characters longer (#2927 by @Laotree).
- Move a `ui.Toasts` action whose label needs more than 40% of the row onto its own line under the title and description, at the trailing edge, instead of squeezing them to a word per line (#3023 by @houko).
- Redraw a `ui.Button` glyph when its `Icon` func reads a signal that changes, as its `TextFunc` label does (#2774).
- A share extension whose executable has no `LC_MAIN` entry point is refused with the `_NSExtensionMain` entry App Store Connect requires, as one entering elsewhere is (#2756 by @houko).
- A single-line input on iOS draws a value longer than it on one line, clipped, while it is not being edited, instead of wrapping it under its height (#2724 by @houko).
- A single-line input on iOS ends a value longer than it in an ellipsis at its content box while it is not being edited, instead of drawing it on past its padding and its edge (#2749 by @houko).
- Land an animated `Ref.ScrollToIndexAt` on its row when the rows on the way are measured, even hundreds of rows past the measured ones, instead of stopping short of it with the list still pinned (#2719 by @houko).
- Fill the whole QuickLook thumbnail at Retina scale instead of its bottom-left quarter (#2731 by @oneo-me).
- Show the app's icon and name in the iOS share extension and say the share was saved and to open the app, or why it failed, in the app's languages, then close the whole share sheet, which completing before the extension's view appeared had left open over an undismissable view; a failure cancels the request with its error and a provider that never answers times out after 30 seconds (#2668 by @houko).
- Link the iOS share extension with `_NSExtensionMain` as its entry point, which App Store Connect requires (error 90898), and fail `nsgo build` when it is not (#2718 by @houko).
- Measure a wrapped text on Apple platforms at the width it is drawn at, so a line that fits by under half a point no longer leaves a blank line under the paragraph (#2733 by @houko).
- Scroll a scroll view in `nsgotest` `Drag` and `Scroll` on watchOS simulators whose SwiftUI ignores the simulated finger (#2734).
- `nsgotest`'s `WaitFor` fails naming how many views a selector matches and how to narrow it, instead of a generic timeout, when it matches several (#3040 by @houko).
- Keep DOM updates and canvas sprites batched on the web without requiring `'unsafe-eval'` (#2915 by @houko).
- Keep web apps running when a privacy extension such as AdGuard answers `navigator.getBattery` with a stand-in that cannot be listened to; the app no longer exits on start and stops taking input.
- Keep web apps styled under same-origin Content Security Policies that disallow inline styles (#2916 by @houko).
- Stop `core` importing `net` on Windows through the crash report lock's `golang.org/x/sys/windows` import, so an offline app links networking only through its backend or its own code (#2989 by @houko).
- Stop a Windows window from crashing on a frame whose changes all lie outside it (#2757 by @oneo-me).
- Draw the system resize border and rounded corners on Windows windows with a hidden title bar and a Mica backdrop (#3014 by @eurake).
- Keep Windows multiline input scrolling stable across pastes and UI commits, with working scrollbar dragging and scroll commands (#2802, #2803 by @ayuayue).
- Restore keyboard editing when a populated Windows text field becomes editable again (#3012 by @coderxuzy).
- Keep Windows multiline input scrolling at the user's chosen position after pasting or navigating to the end (#2661 by @ayuayue).
- Windows text selections keep extending as a held mouse drag reaches or passes a scroll viewport edge (#2808 by @ayuayue).
- Let Windows `WindowDragOn` regions drag when a later sibling has transformed descendants, `PointerEventsBoxNone`, or overflow (#2804 by @jiaz).
- Size centered zoomable scroll content to its visible bounds, re-center it after iOS viewport resizes, and stop cancelled Android zoom drags without momentum.

</details>
## [0.6.0] - 2026-12-10

### Breaking changes

- Standalone Android builds (`nsgo build -target android_arm64`) no longer bundle Google Play Review, Play In-App Updates, or `play-services-*` bytecode in `classes.dex`, as the Android SDK License prohibits redistributing them (#3111, #3634). Apps that need Google Play Review or Play In-App Updates on Android should build with `nsgo build -embed` and add `com.google.android.play:review` / `com.google.android.play:app-update` in their host Gradle build (with the keep rules in `internal/platform/android/runtime/play-review.pro`).
- Change `core.Keyframes` from `uint8` to a comparable value type holding either a built-in set (`core.KeyframesSpin`, `core.KeyframesPing`, `core.KeyframesPulse`, `core.KeyframesBounce`, now variables rather than constants) or a custom set from `core.CustomKeyframes` (#2873): replace any `k != 0` check with `k.Active()` (or `anim.Active()`) and compare custom animations with `Equal`.
- Replace `core.RSXform` and `Drawing.DrawAtlas(img, rects, xforms, alphas)` with `core.AtlasTransform` (a 2×3 affine transform `{A, B, C, D, TX, TY}`) and `Drawing.DrawAtlas(img, sprites []core.AtlasSprite)`, where `core.AtlasSprite` carries `Rect`, `Transform` and a multiply `Color` (zero meaning opaque white, matching `CanvasVertex.Color` and `DrawTintedImageFrom`) (#2683): pass a `[]core.AtlasSprite` slice instead of parallel `rects`, `xforms` and `alphas` slices, map `RSXform{SCos: c, SSin: s, TX: x, TY: y}` to `AtlasTransform{A: c, B: s, C: -s, D: c, TX: x, TY: y}`, and replace per-sprite alpha with `Color: core.RGBA(0xffffff, alpha)`.
- Replace `core.CanvasMesh` and `DrawOp.Mesh` with `Drawing.Vertices`, `DrawOp.VertexStart`, `DrawOp.VertexLen`, and `Drawing.MeshVertices(op)` (and move `DrawOp.ImageRect()` to `Drawing.ImageRect(op)`) (#3287): read recorded mesh triangles through `d.MeshVertices(&op)` instead of `op.Mesh.Vertices`.
- `core.KeyLabel` now takes a fourth `lang string` BCP 47 tag for localized key words (#2933 by @houko): pass a language tag (or `""` for English), or call `cx.KeyLabel(key)` to follow the app's language:

  ```go
  core.KeyLabel("mod+space", os, apple, lang)
  ```
- Rename `project.MiniGameSubpackage` to `project.Subpackage` and `project.MatchMiniGameResource` to `project.MatchSubpackageResource` so `miniprogram.subpackages` and `minigame.subpackages` share them (#3102): replace each `project.MiniGameSubpackage` with `project.Subpackage` and each `project.MatchMiniGameResource` with `project.MatchSubpackageResource`.
- `nsgo dev -preview` no longer offers the app's TSX theme (#3207 by @oneo-me).
- TSX moves out of NSGo into [nsgo-tsx](https://github.com/nsgo-dev/nsgo-tsx), a module of its own with its plugin, templates and examples (#3157 by @oneo-me, #3535): when upgrading a TSX app from v0.5.0 or earlier, replace `github.com/nsgo-dev/nsgo/tsx` with `github.com/nsgo-dev/nsgo-tsx/pkg/tsx`.

  For old `github.com/nsgo-dev/nsgo/tsx/...` imports, keep the suffix under `github.com/nsgo-dev/nsgo-tsx/pkg/`: `compiler`, `bundler`, `tsxtest`, `ui`, `ui/chat`, `ui/richeditor`, `editor`, `diff`, `textview`, `richeditor` and `terminal` all keep their names. The old `github.com/nsgo-dev/nsgo/tsx/pkg` instead becomes `github.com/nsgo-dev/nsgo-tsx/pkg/nsgopkg`; use `nsgopkg` to qualify its names.

  In the app's module, drop the old tool if it is pinned, add the new one and tidy the dependencies:

  ```sh
  go mod edit -droptool=github.com/nsgo-dev/nsgo/tsx/cmd/nsgo-tsx
  go get -tool github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx
  go mod tidy
  ```

  Enable the new plugin in `nsgo.yaml` (replace the old plugin entry if present) and move any `theme`, `tailwind`, `status_bar`, `capabilities` and `limits` settings under it:

  ```yaml
  plugins:
    github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx:
      theme: theme.json
      tailwind:
        colors: { brand: { 500: "#7c3aed" } }
      status_bar:
        foreground: light
      capabilities:
        host: [greet]
      limits: default
  ```

  Use `nsgo init -template github.com/nsgo-dev/nsgo-tsx#tsx myapp` instead of the built-in `tsx` template. On the same module path, `#mixed` replaces `tsx-mixed` and `#server-todolist` replaces `server-tsx-todolist`; `#notes` and `#plugin` are also available.

  In the app's module, use `nsgo tsx keygen`, `nsgo tsx certify`, `nsgo tsx publish -cert …`, `nsgo tsx verify`, `nsgo tsx revoke`, `nsgo tsx manifest` and `nsgo tsx verify-manifest` for TSX package and manifest signing. Store publishing still uses `nsgo publish`.
- Make `core.TextSelection.Bounds` the box of the selected lines rather than of the texts the selection touches, on every target but Android (#3249 by @iFwu): an app that wants a whole text's box reads it from the text's `Ref.Bounds`.
- Move `ui.ShellTab.TestID` from each section's container view to its tab or action button in the bar (and the system bar item's identifier) (#3226): move any test ID meant for a section's container view to `ui.ShellTab.SectionTestID`.
- `nsgo dev -limits` is the `limits` setting of nsgo-tsx's plugin (#3155 by @oneo-me): set `limits: default`, or limits such as `limits: nodes=1000,call=500ms`, under the plugin in `nsgo.yaml`, or pass `-plugin tsx.limits=default` for one run.
- A web release's `nsgo.json` lists the realm's scripts, the runtime's first, in `scripts` alone, without `runtime` (#3155 by @oneo-me): a page that loads a release with its own loader reads the runtime from `scripts[0]`.
- `nsgo keygen` prints update keys alone; existing update and TSX signing keys stay valid (#3156 by @oneo-me).
- `project.Config.ParseCapabilities` is gone, as `project` no longer reads capabilities (#3156 by @oneo-me): a tool reading them takes nsgo-tsx's plugin settings from `Config.ParsePlugins`.
- `ui` adapts to the device and the window only where the app asks with `ui.SetAdapt`, so phones and tablets now show the same 28-point controls and centered dialogs as desktops by default (#3349): to keep touch sizes and a phone's sheets, call it at the root,

  ```go
  func Root(cx *core.Scope) core.Node {
  	ui.SetAdapt(cx, ui.Adapt{Touch: ui.TouchAuto, Compact: ui.CompactAuto})
  	// ...
  }
  ```

  or `ui.TouchOn` and `ui.CompactOn` to apply a way on every device, and change `ui.AdaptOf(cx)` in a subtree that adapts another way.
- Remove `Presentation` from `ui.Menu`, `ui.ContextMenu`, `ui.Select`, `ui.Combobox` and `ui.DatePicker` (#3349): drop the field, and give the subtree `ui.Adapt{Compact: ui.CompactOn}` where it set `base.PresentSheet`, or `ui.CompactAuto` for sheets in windows narrower than 600 points. `base`'s components keep `Presentation`.
- Remove `ui.Switch.Variant`, `ui.SwitchVariant`, `ui.SwitchDefault` and `ui.SwitchSystem` (#3349): drop `Variant`, and give the subtree `ui.Adapt{System: ui.SystemOn}` where it set `ui.SwitchSystem`, or `ui.SystemAuto` for the system's switch on macOS and iOS alone.
- `core.Scope.CheckForUpdates` takes a `core.UpdateRequest` in place of its background flag (#2983 by @houko): replace `cx.CheckForUpdates(background, done)` with

  ```go
  cx.CheckForUpdates(core.UpdateRequest{Background: background}, done)
  ```
- Change `project.WebConfig.Offline` from `bool` to `project.WebOfflineConfig` so `web.offline` supports both boolean and selective-precache mapping forms in `nsgo.yaml` (#2689): in Go tools reading `project.Config`, replace `cfg.Web.Offline` checks with `cfg.Web.Offline.Enabled` (and set `project.WebOfflineConfig{Enabled: true, PrecacheAll: true}` instead of `true`).

### Highlights

- End-to-end store publishing and signing: `nsgo publish` now plans and resumes full releases across App Store Connect, Google Play, Microsoft Store, Steam and Android channel stores—covering TestFlight, in-app purchases, pricing, privacy and data safety declarations, Game Center and Play Games, reviews, and post-release vitals—paired with automatic Apple signing in `nsgo sign`.
- Go tool plugins (`toolplugin` and `nsgo.yaml`'s `plugins`) let external tools join `nsgo build`, `dev`, `check` and `test`; TSX moves out into its own [nsgo-tsx](https://github.com/nsgo-dev/nsgo-tsx) module and plugin (see Breaking changes for how to migrate).
- `ui.SetAdapt` opts subtrees into touch sizing, compact sheets and system switches explicitly, anchored desktop overlays now extend past small windows on macOS, Windows and Linux, and new packages add system keyboard extensions (`keyboard`), screen capture (`screencapture`), device attestation (`attest`) and in-process desktop native extensions (`nativeext`).
- Release tree-shaking, lazy startup probes, and post-link WebAssembly splitting (`wasmsplit` with `core.Deferred`) shrink bundles across every target and load large web and mini-program apps in chunks, while per-view memory drops by over 40% and builds and hot reloads run faster.
- Offscreen hardware GPU rendering without a window (`gpu.NewHardwareRenderer`), incremental streaming Markdown in `TextView`, precompiled shaders (`nsgo shader`), inline tokens in `chat.Composer`, and `SwipeActions` on rows.

### Features

- Add `nsgo publish release` to plan (`-plan`, `-json`) and run one idempotent, resumable release across App Store Connect and Google Play with step checkpointing, remote metadata/media diffs, build reuse, and review submission or rollout support (#2641).
- Add `nsgo sign` (with `-target` and `-dry-run`) to register missing Apple bundle IDs and capabilities, select or create App Store distribution and Mac installer certificates, and cache App Store provisioning profiles used by `nsgo build` when `sign.*` is unset (#2626).
- Add tool plugins, Go tools an app's `go.mod` pins and `nsgo.yaml`'s `plugins` enables, which join `nsgo build`, `dev`, `check` and `test` through package `toolplugin`, with `-plugin name.setting=value` on `build` and `dev`, and run a module tool named `nsgo-X` as the extension `nsgo X` (#3155 by @oneo-me).
- `ui.SetAdapt` adapts a subtree three ways, each off, automatic or on with modes of its own: `Touch` (`ui.TouchAuto` on touch screens) grows buttons by their padding and sizes single-line fields, pickers, `ui.NumberInput`, OTP cells and form rows for a finger, which lines a field up with a button beside it; `Compact` (`ui.CompactAuto` in windows narrower than 600 points, following resizes) opens dialogs, menus and pickers as sheets; and `System` (`ui.SystemAuto` on macOS and iOS, `ui.SystemOn` on Android too) shows the platform's own switch. Each playground in the gallery shows the ways its component follows as knobs (#3349, #3236).
- Show menus, popovers, a `Select`'s list, tooltips and every other anchored overlay past the edges of their window on macOS, Windows and Linux, as the system's menus do, so a small window no longer flips, shrinks or scrolls them inside it (#3379 by @oneo-me).
- Add post-link WebAssembly splitting (`cmd/nsgo/internal/wasmsplit`), `nsgo.yaml`'s `wasm` configuration (`split`, `mode`: `shared`/`memregs`/`data`, `max_chunk_bytes`, `externalize_data`, `chunks`), and `core.Deferred` / `core.LoadChunk` so large web, mini program and mini game apps split across boot, data and on-demand lazy chunks while staying synchronous with zero overhead on native targets.
- Render offscreen on the hardware GPU without a window through `gpu.NewHardwareRenderer`, with Metal on macOS and iOS, Direct3D 11 on Windows and OpenGL on Linux, whose `WaitIdle` delivers readbacks on the rendering goroutine and which returns `gpu.ErrUnsupported` where no hardware GPU is, so callers fall back to `gpu.NewSoftwareRenderer` (#3205 by @oneo-me).
- Add `textview.MarkdownStream` (`NewMarkdownStream`, `Update`, `Reset`) and automatic incremental Markdown parsing in `TextView`, including strict fenced code block and pipe table checkpoints, definition-aware incremental edits, and pointer-shared settled blocks.
- Reduced release bundle sizes across macOS, iOS, Windows, Linux, Android, web, and mini programs by stripping DevTools/trace hooks and unused embedded license notices in release builds, removing heavy accidental stdlib/vendor imports (`crypto/sha256`, `crypto/rand`, `go.yaml.in/yaml/v3`, `encoding/xml`, `encoding/json`, `regexp`, `golang.org/x/text/language`), splitting pure-SVG rasterization (`svgdecode`) from pure-Go raster decoders on Apple and Android, wiring on-demand `driver.Service` enablers across all major backends, converting package-level `sync.OnceValue`/`sync.OnceFunc` initializers to zero-init helpers, and tightening Brotli/gzip/Deflate/PNG compression in `cmd/nsgo`.
- Shrink per-view structures across `core`, `internal/layout`, and the macOS, iOS, web and Windows backends, cache identical static `Icon` drawings, and reuse `Each` row state to cut mount memory by over 40% and single-row update allocations by 36x (#3399 by @oneo-me).
- Require Go 1.27.5 (#3546): an app that declares this floor selects it automatically through `GOTOOLCHAIN`; if `GOTOOLCHAIN` names a fixed toolchain, install and select Go 1.27.5 or later. Raise an older `go` line in the app's `go.mod` once with `go get` or `go mod tidy` when updating NSGo.

### Bug fixes

- Dispatch all windowed Linux Pango, Cairo and Fontconfig work onto the GTK main thread (with main-thread wait draining during resize, keydown and shutdown, direct main-thread `PangoFont` reuse, and a package mutex for windowless offscreen rendering) to eliminate random `SIGSEGV` crashes in Cairo's shared FreeType face pool.
- Fix memory retention leaks in `base/richeditor`'s table-map cache, `core`'s `ViewStyle` cache and discarded-node cleanup, `base/textview/highlight`, `base/editor`, `base/terminal`, `nsgotest`, and macOS and web view deletion (#3399 by @oneo-me).
- Stop Android 12+ apps crashing when a container with a backdrop-filtered view redraws while a nested one stays cached (#3195 by @henry-wm).
- Stop a macOS app from crashing when an overlay shown past its window closes, as the window notifications AppKit posts while the panel resigns key or orders out re-entered the close and released the panel twice (by @Moraxyc).
- Sign iOS, tvOS, watchOS and extension bundles with explicit `keychain-access-groups` (`<TEAM>.<bundle id>` by default, matching Xcode automatic signing) instead of copying a provisioning profile's `<TEAM>.*` wildcard, and pin `core.Secrets` on those platforms to an explicit `kSecAttrAccessGroup` with one-time migration from legacy wildcard entries (#2703).
- Let input methods move a rich editor's caret: its hidden input holds the document's textblocks, a line each, and follows the input's selection, so Android keyboards' cursor swipes move it from one paragraph to the next, iOS's space bar trackpad moves it up and down through the editor's lines, and iOS reports a Backspace at the start of a non-empty field. The headless `nsgotest` field types and deletes at its selection (#3487 by @XiaoMengXinX).
- Parent the desktop main window opened by `SetMainView` and additional iPadOS scenes to the `AppRoot` scope so `Key.Provide` values set on the app scope remain visible via `Key.Use`, including after `desktop.OnReopen` (#3450 by @oneo-me).
- Scroll large `base/datatable.DataTable` views 1:1 in content points over a sliding window instead of scaling scroll input past 3 000 000 points, matching ordinary `Scroll` and `List` mouse-wheel, trackpad and touch feel while mapping the scroll bar over the full range via `Scroll.VirtualRange`, and forward wheel scrolling over the table header to the body.

<details>
<summary>More changes</summary>

#### Features

- `core.RequestAgeRange` and `Env.CanRequestAgeRange` for platform age signals without collecting birth dates: Apple's Declared Age Range on iOS 26+ when `nsgo.yaml` sets `ios.declared_age_range: true` (`com.apple.developer.declared-age-range`), Google Play Age Signals on Android through an opt-in reflection hook (`AgeSignals.java`), and `nsgotest.App.AgeRangeAnswer` / `App.AgeRangeRequests` for headless tests (#2680).
- Support `android.channels` in `nsgo.yaml`, `nsgo build -android-channel <name>|all` for per-store v2-stamped Android APKs, `mobile.InstallChannel(cx)` at run time, and `nsgo publish -store appgallery|xiaomi|oppo|vivo|taptap` for publishing channel APKs outside Google Play (#2694).
- Android embedding hosts can opt in to starting and continuing long audio playback while the view is hidden or detached from its window (#3263 by @henry-wm).
- Android apps that set `android.media_playback` keep publishing Now Playing and playing `audio.Player`s in the background, through a media playback foreground service, including the next track an end callback starts (#3301 by @Heyana).
- Publish Now Playing metadata, artwork and `MediaStyle` transport controls on Android through `MediaSession`, and route system media commands back to `Scope.OnMediaCommand` (#3210 by @abenoharukas).
- Play animated PNGs (APNG) in `Image` on Windows and Linux, as Apple platforms and the web already do (by @Aleksanaa).
- Create, list, revoke and check roles for App Store Connect API keys via a cached Apple web session (`nsgo publish apple api-keys create|list|revoke|check`) and verify the configured key's role before uploading with `-check-role` on `nsgo publish ios|macos`, `nsgo publish -store appstore` and `nsgo publish games` (#2637).
- Create an App Store Connect app record from `nsgo.yaml` and `store/listing.yaml` with opt-in, idempotent `nsgo publish apple create` (`-dry-run` and `-access full|limited` supported) using the cached Apple web session (#2625).
- Sync App Store Connect age rating, content rights, non-exempt encryption declarations/documents and custom EULA idempotently from `store/app_store/declarations.yaml` in `nsgo publish -store appstore` (with `-dry-run` diffing and automatic suppression of the `compliance.app_store.age_rating` reminder) (#2619).
- Publish the App Store's App Privacy declaration from `app_privacy_details.json` with opt-in `nsgo publish -app-privacy` (`-dry-run` supported) backed by a shared, cached Apple web session (`nsgo publish apple login|status|logout`) (#2606).
- Manage App Store sandbox testers for purchase testing with `nsgo publish sandbox list|update|clear-history` via the App Store Connect v2 API key and opt-in `nsgo publish sandbox create|delete -web` via a cached Apple web session (#2631).
- `core.PermissionTracking` for App Tracking Transparency (`ATTrackingManager`) on iOS 14+, tvOS 14+ and macOS 11+, deferring prompts until the app is active and requiring `NSUserTrackingUsageDescription` in `apple.info` (#2679)
- Create missing App Groups, iCloud containers and Services IDs (`apple.services_id`) declared in `nsgo.yaml` and assign them to the app's and extensions' Bundle IDs via opt-in `nsgo publish apple ids` (`-dry-run` supported) using the cached Apple Developer Portal web session (#2627).
- Publish App Store territory availability, price schedules, scheduled price changes and pre-orders idempotently from `store/app_store/pricing.yaml` via `nsgo publish -store appstore`, with `-dry-run` price equalization previews and validation rejecting unsupported Google Play app pricing fields (#2624).
- Release manually held App Store versions (`nsgo publish appstore release`) and enable, inspect, pause, resume, complete or disable 7-day phased releases (`nsgo publish appstore phased-release`, `app_store.phased_release` in `listing.yaml`, or `-phased-release`) with state validation before writes (#2620).
- Add `nsgo publish review` (with `-build`, `-dry-run` and `-cancel`) to check App Store Connect readiness, attach the processed build, write `store/review.yaml` review details and `app_store.release_type`, and submit or withdraw an App Store version for review (#2615).
- Report audio interruptions (`audio.OnInterruption`), output route changes (`audio.OnRouteChange`), other apps' audio (`audio.OtherAudioPlaying`, `audio.OnOtherAudioChange`), web's first allowed gesture (`audio.Allowed`, `audio.OnAllowed`), and player pause reasons (`audio.PlayerOptions.OnPause`, `audio.Player.PauseReason`) (#2675).
- Add `audio.Playback.Pause`, `Resume`, and `Paused` for pausing sound playbacks without ending them, and `audio.SetMonoOutput` to mix sounds, players, and pull PCM output down to mono (#2676).
- Open authenticated HTTP audio and seekable reader sources in native players through `audio/stream` (#3268 by @henry-wm).
- Let apps use their own font sizes as the iPhone baseline for Dynamic Type with `nsgo.UseAuthoredFontSizes()`.
- Support registering read-only MCP resources with `automation.RegisterResource` and reading them in tests with `automation.ReadResource`, served by `nsgo mcp` over `resources/list` and `resources/read` (#2722).
- Show a button's keyboard shortcut after its text with `ui.Button.Shortcut`, which stays whole while the text ellipsizes (#3197 by @houko).
- `base/camera`: add `View.FitInsets` and `State.SetInsets` for per-edge chrome insets across `Fit`, `FitBounds`, `Center`, `Reveal` and centered `ZoomIn`/`ZoomOut` (#3594), and expose `State.ZoomLimits`, `State.CanZoomIn` and `State.CanZoomOut` (#3595).
- `core.ImageColorSpace` (`ImageColorSpaceSRGB`, `ImageColorSpaceDisplayP3`, `ImageColorSpaceExtendedLinearSRGB`) on `core.ImageSource` and `Drawing.SetColorSpace`, plus `Env.WideColor()` reporting wide-gamut surface capability across Apple, Windows, Android and the web (with Linux documented as sRGB-only) (#2799)
- Add an inline token model (`Draft`, `Run`, `Token`) to `ui/chat.Composer` (`Tokens`, `OnTokensChange`, `OnSubmit`, `RenderToken`, `Suggestion.Token`, `Trigger.OnAcceptRun`) with atomic inline chips, arrow stepping, whole-token Backspace/Delete, Undo/Redo, label copy, accessible label-with-kind reading, IME composition around chips, and custom-editor hooks on `core.Suggest` (#3009).
- Add `PlaceholderFunc`, `SearchLabelFunc`, `EmptyTextFunc` and `LoadingTextFunc` to `ui.Command` (and `PlaceholderFunc` and `SearchLabelFunc` to `base.Command`) so a command palette's placeholder, search label, empty and loading texts update in place while it shows (#3170).
- Support sRGB ETC2 texture formats (`gpu.FormatETC2RGB8UnormSRGB`, `gpu.FormatETC2RGBA8UnormSRGB`) and per-device compressed texture uploads across `gpu` backends (#2684).
- Support GPU-compressed textures (`core.ImageSource.Compressed`, `core.CompressedImage`, and KTX2 containers in `ImageSource.Data` / `URI`) for `core.Image`, `core.Canvas` (`DrawImage*`, `DrawAtlas`, `DrawVertices`), `core.Shader`, and `gpu.Device.CreateTextureFromImage`, with native GPU uploads on supported backends and cached one-time CPU decode fallback elsewhere (#2684).
- Prepare and mix continuous PCM tracks with gapless transitions, crossfades, and seekable WAV input through `audio/sequence` (#3281 by @henry-wm).
- Add `TestIDFunc` to `core.View`, `core.Text`, and `core.Image` so recycled slots can update test IDs reactively in place (#3344 by @Heyana).
- Add `core.CustomKeyframes` and `core.KeyframeStep` for custom keyframe animation stops across opacity, scale, horizontal and vertical translation, rotation and per-step easing, with reduced-motion handling across all targets (#2873).
- Add `desktop.WatchPointer` and `desktop.CanWatchPointer` to observe global pointer moves, drags, clicks and scrolls with monotonic timestamps across other apps on macOS, Windows and X11, plus `nsgotest.App.PointerEvent` for tests (#2872).
- Add `desktop.Capabilities` and `core.Env.WindowCapabilities` (`WindowCapabilities`) so apps can query from the app scope or a tray scope before opening any window whether new windows and panels can be placed, change level, open transparent, be excluded from capture, skip the taskbar, span workspaces or dock to a display edge (#2906).
- Detect pending or expired Apple Developer agreements before App Store Connect uploads and add `nsgo publish agreements` (`status`, `download`, `accept -confirm`) using a cached Apple web session (#2628).
- Start processes beside the app in `nsgo dev` with `nsgo.yaml`'s `dev.services`, in order once each `ready` address or command answers, restarted when their `watch` files or `dev.services` change and stopped with their process groups when `dev` ends, give the app `dev.env` on every target but mini programs, built into phone and web dev builds with `localhost` URLs reaching this machine, and skip both with `-services=false` (#3206 by @houko).
- Add package `attest` for Apple App Attest / DeviceCheck and Android Play Integrity Standard API, with `apple.app_attest` and `android.play_integrity_project` in `nsgo.yaml`, `nsgotest` fakes, and the stdlib-only `attest/appattest` server verifier (#2681).
- Add `BackdropStyle` and `BackdropStyleFunc` to `ui.Dialog` to override the backdrop on both centered dialogs and sheets (#3058).
- `diff.DiffView`'s `FitContent` sizes a view to its rows, annotations and expanded gaps and leaves scrolling to the scroll view around it, so several diffs stack in one scroll (#3300 by @im-apratap).
- Support per-sprite sRGB+alpha multiply tint colors and full 2×3 affine transforms (including horizontal/vertical mirroring and non-uniform scaling) in `Drawing.DrawAtlas` across Apple, Windows, Linux, Android, Web, mini programs, HarmonyOS and shaded canvases while staying allocation-free on steady-state redraws (#2683).
- Report system accessibility preferences (`Captions`, `MonoAudio`, `DifferentiateWithoutColor`, `DimFlashingLights` and `SwitchControl`) reactively on `core.Env` and pin them in `nsgotest.Environment` (#2677).
- Add `core.Env.HardwareKeyboard()` and `core.Environment.HardwareKeyboard` to report whether a physical keyboard is attached on desktops, iOS/iPadOS/tvOS, Android, the web and `nsgotest` (#3241).
- Add `examples/feed`, an adaptive Material 3 community reader example with compact, medium, and expanded split layouts, destination fade-through, swipable category tabs, layered page-stack transitions, and an adaptive modal sheet (#3448 by @oneo-me).
- `file_types` entries now accept `folders: true` without extensions, registering `public.folder` with `LSHandlerRank: Alternate` in macOS `Info.plist` (so `desktop.AddRecentFile` keeps folders in Open Recent and the Dock menu) and `inode/directory` in Linux desktop entries (#3596).
- Add `core.WrapRegion`, which builds a node in place of each branch, fallback or row a `Show`, `Dynamic`, `Catch`, `Presence`, `PresenceOf`, `Suspense` or `Each` builds (#2975 by @houko).
- Controller mapping layer in package `gamepad` with a built-in SDL GameControllerDB database, `gamepad.AddMappings`, `Pad.Mapped`, browser non-standard layout mapping, Linux evdev database lookup, and Windows Raw HID support including DualShock 4, DualSense and Switch Pro controllers (#2682).
- `gamepad.Pad.Motion` reports a controller's gyroscope in radians per second, read from the Switch Pro Controller's 0x30 reports on Windows and from the Linux `hid-nintendo` IMU node (#3557 by @operaodev).
- Add `gameservices.IdentityProof` (`gameservices.Proof`) for server-verifiable Game Center identity signatures on Apple platforms and Play Games server auth codes on Android (configured via `android.play_games.server_client_id`), together with the stdlib-only `gameservices/verify` server verification package (#2678).
- Run offline Google Play preflight checks before `nsgo publish -target android` uploads an App Bundle and add `nsgo publish preflight [manifest|permissions|signing]` with `-json` output and `compliance.google_play.acknowledged` in `nsgo.yaml` (#2633).
- Report the graphics API a GPU device runs on in `gpu.AdapterInfo.API`, a `gpu.GraphicsAPI` of stable strings (`software`, `metal`, `direct3d11`, `opengl`, `opengles`, `webgpu`, `webgl2`) that every backend sets (#3608 by @houko).
- Support `atomic<u32>`, `atomic<i32>`, `var<workgroup>`, and WGSL `atomic*` built-ins in `gpu.CompileWGSL` compute shaders across WGSL, MSL, HLSL, GLSL/GLES emitters and the headless software GPU (#3389).
- Read back `RGBA16Float` and `RGB10A2Unorm` textures, and `RGBA32Float`, `R32Float` and `RG11B10Float` ones where the device creates them, with `gpu.Device.ReadTexture` on Metal and OpenGL in the software GPU's byte layout, which Direct3D 11 already returned, so HDR frames rendered with `gpu.NewHardwareRenderer` read back as they do on `gpu.NewSoftwareRenderer` (#3606 by @houko).
- Link the hardware GPU backend of `gpu.NewHardwareRenderer` into a program that is not an NSGo app with a blank import of `gpu/headless`, which starts no app runtime, locks no thread to main and leaves `os.Args` alone (#3607 by @houko).
- Add `RenderPass.DrawIndirect` and `RenderPass.DrawIndexedIndirect` across the software renderer and native GPU backends (#3063).
- Add `gpu.Device.CreateTextureFromSource`, `gpu.AlphaMode`, `gpu.TextureDesc.GenerateMipmaps` and `core.ImageError` (`core.ImageNetwork`, `core.ImageDecode`) to decode encoded image sources into 2D GPU textures asynchronously with each platform's decoder, including `createImageBitmap` on the web (#2685).
- Implement per-pass GPU timestamp queries (`RenderPassDesc.TimingLabel` and `Device.CreateTimestampQuery`) on Metal, Direct3D 11, Linux OpenGL 3.3 / ES 3.0, WebGPU, and WebGL 2 when supported by the driver (#3112).
- `ui.IconButton.Shortcut` displays the platform-formatted keyboard shortcut beside the button's tooltip text on desktops (hidden on touch screens), matching `ui.Button.Shortcut` (#3597).
- Add `core.Image.MaxPixels` to cap the longer side an image decodes at on Apple targets, and `core.List.MaxCells` to bound a list's spare recycled cell pool by disposing older cells first (#3291 by @Heyana).
- Let `nsgo init` take NSGo's module templates by name, such as `nsgo init -template server-todolist` (#3199 by @houko).
- Report the current interface orientation on `core.Env.InterfaceOrientation` across iOS, Android and the web, add `core.SensorVector.InOrientation` to rotate device-frame sensor vectors into interface coordinates, and add `nsgotest.InterfaceOrientation` and `App.SetInterfaceOrientation` to pin it in tests (#2696).
- Add `apple.keychain_access_groups` in `nsgo.yaml` to declare explicit Apple keychain access groups validated against signing profiles, including temporary `"*"` entries for migrating secrets from earlier wildcard-signed IPAs (#2703).
- Follow Control and Emacs keys from an iPad's or iPhone's hardware keyboard in `base/richeditor`, which `Input.OnTextCommand` now reports on iOS as on macOS (#3250 by @iFwu).
- Hand vertical drags over an iOS overlay to its `View.ScrollTarget`, with edge bounce and release momentum (#2610).
- Run Kage programs (`core.CompileShader`) in `core.ShaderEffect`, `core.ScreenEffect`, `core.ShaderTransition`, `core.ScreenTransition` and `core.TransitionShader` across all backends, bind auxiliary `Images`/`ImagesFunc` textures (`image1At`–`image3At`) on `core.ShaderEffect` and `core.ScreenEffect`, and report unavailable or incompatible programs through `OnError` (#2686).
- Add `keyboard` package, `nsgo.RunKeyboard`, `nsgo.yaml`'s `keyboard` configuration, `nsgotest.StartKeyboard`, and `nsgo build` packaging for system keyboard extensions and input methods on iOS (`com.apple.keyboard-service`), macOS (`InputMethodKit`) and Linux (`IBus`), with `examples/keyboard`.
- Set `NSGO_LOG` to `debug`, `info`, `warn` or `error` to choose the lowest level NSGo writes; error-level diagnostics now reach Apple's unified log as errors (#3582 by @Laotree).
- Report GDK's active Linux display server (`"x11"`, `"wayland"`, or empty off Linux) in `core.Environment.DisplayServer` and `core.Env.DisplayServer()` (#2870).
- Add `core.List.RowType` and `core.ListRow.Type` to pool spare list cells by row kind for mixed-shape lists without rebuilding native views, and log a one-time diagnostic when reusing list cells rebuilds view subtrees.
- Pre-resolve visual-only `Hover` and `Active` style overrides (`driver.InteractionLook`) and apply them immediately on the macOS main thread on pointer enter/leave and press down/up before the engine commit arrives.
- `core.Scope.OnMemoryPressure` delivers `core.MemoryPressureWarning` and `core.MemoryPressureCritical` events on iOS, tvOS, macOS, Android, HarmonyOS, Windows and Linux, trims NSGo's rebuildable image caches and idle decoded sounds and runs `debug.FreeOSMemory` after handlers return, and can be driven in headless tests with `nsgotest.App.SimulateMemoryPressure` (#2673).
- Forward physical keyboard input (`onKeyDown` / `onKeyUp`) in mini games on desktop WeChat and other hosts that provide them (#3153).
- Report the capsule WeChat and Douyin keep over a mini game's top right corner as `miniprogram.MenuButton` (`Env.MenuButton` in core), so a game can keep its buttons out of it while `Env.SafeArea` stays the system's (#3116 by @houko).
- Lay mini program resources out in subpackages from `nsgo.yaml`'s `miniprogram.subpackages`, declare them in `app.json` (`subPackages` and `preloadRule`), check the 2 MB package limits after layout, and load them before start or lazily on first read (#3102).
- Add package `nativeext`, a versioned in-process desktop native extension C ABI (`nsgo_nativeext_entry_v1`), YAML manifest and integrity verifier, opaque handle tables, engine-goroutine callback scheduler, and `examples/nativeext` on macOS, Windows, and Linux (#3305).
- Let macOS windows with Liquid Glass opt into native inactive title bars and glass (#1921 by @iFwu).
- Add `Scope.WordRange` and `Scope.NextWord`, and use native Apple `CFStringTokenizer` (with UAX #29 fallback elsewhere) plus character-under-pointer hit testing for word selection and word movement across selectable text and `base/richeditor` (#3253 by @iFwu).
- Bind native navigation back labels with `HeaderBackTitleFunc` (#2700 by @J4ck1e2000).
- Give notifications buttons and text replies with `core.Notification.Actions`, heard through `cx.OnNotificationAction` without bringing the app to the front, on macOS, iOS, watchOS, Android, Windows and Linux where the notification server offers them, reported by `Env.CanNotificationActions` and `Env.CanNotificationReply`, and chosen in tests with `nsgotest`'s `App.ChooseNotificationAction` (#3008 by @houko).
- Choose a notification's sound with `core.Notification.Sound`: a sound file in the app's resources on macOS, iOS, watchOS, Android, Linux and MSIX-packaged Windows apps, or a sound the platform names on Windows and Linux, also for notifications scheduled while the app does not run, reported by `Env.CanNotificationSound` and recorded in `nsgotest`'s `App.Notifications` (#3026 by @houko).
- Support `nsgotest.App.ClickTray` on macOS, Windows and Linux targets so target tests can click tray icons natively and screenshot opened panels (#2880).
- Add `nsgotest.DisplayRate` to simulate headless display refresh rates other than 60 Hz and `PreferredFrameRate()` on `nsgotest.App`, `Surface`, and `Overlay` to inspect the `core.FrameRateRange` an app last requested (#2791).
- Add `nsgotest.App.HotKey` to press registered global shortcuts in headless tests, failing when no live registration matches or when the shortcut is taken or unsupported (#2855).
- Add `nsgotest.App.MiniProgramPayments` and `nsgotest.App.MiniProgramPayment` hooks for headless testing of `miniprogram.RequestPayment` (#3289).
- `nsgotest.App.RecentFiles` and `RecentFilesCleared` record `desktop.AddRecentFile` and `desktop.ClearRecentFiles` calls (#3598).
- `nsgotest.App.PickFiles` and `App.PickDirectories` now answer `cx.PickFiles` and `cx.PickDirectories` (recording `FilePicks` / `DirectoryPicks` and cancelling when nil) under `nsgo test -target` on macOS, Windows and Linux without opening a system panel (#3600).
- Add `nsgotest.Surface.Window` returning a snapshot of the `nsgotest.WindowRequest` commands sent by that surface, oldest first, so headless tests can assert panel and secondary-window commands such as `SetWindowFrame`, `Show` and `Hide` (#2876).
- Add `nsgotest.App.Trays` and `nsgotest.App.Tray` returning `nsgotest.Tray` snapshots of live tray icons (`ID`, `Title`, `Tooltip`, `Icon`, `Template`, `HasView`, `Visible`, and view `Surface`), omitting removed icons (#2907).
- `project`, `cmd/nsgo`: add top-level `package` field in `nsgo.yaml` to override `PackageSlug` for installer filenames, Linux package names, and launcher paths (#3566).
- Report `ScreenPosition` on `core.PanEvent` in desktop screen coordinates matching `desktop.Frame` and `desktop.SetWindowFrame`, so a panel can follow a drag from its own `OnPan` handler (#2877).
- Add `PanelOptions.Frame` to show desktop panels at exact screen coordinates without clamping into the visible frame, and `PanelOptions.NoAnimation` to disable show/hide transitions on macOS and Windows (#2839).
- Add optional cross-axis alignment (`core.AlignStart`, `core.AlignCenter`, `core.AlignEnd`) to `Window.ShowAt` and `Window.MoveTo`, and add tracked `Window.Frame()` reporting the real placed frame across macOS, Windows, Linux and `nsgotest` (#2874).
- Add `nsgo.PerformanceMonitor()` `Run` option to show the performance monitor from launch without requiring `--nsgo-fps` (#3684 by @iFwu).
- Validate and upload Google Play's Data safety CSV declaration through `nsgo publish` (`-target android`, `-store play`, or `-data-safety FILE`), skipping unchanged files and silencing the `compliance.google_play.data_safety` store-build reminder once uploaded (#2593).
- Sync declarative Google Play one-time products, purchase options, subscriptions, base plans and offers with regional pricing from `store/products.yaml` in `nsgo publish` (#2630).
- Add `nsgo publish promote` to copy a Google Play release between tracks in one edit without uploading again, with optional `-rollout`, `-listings`, `-replace-staged`, `-dry-run`, and `-changes-not-sent-for-review` (#2621).
- Support Google Play track testers (`google_play.testers` in `store/listing.yaml`), automatic creation of declared custom closed testing tracks, `-dry-run` validation for `-target android`, and Internal App Sharing uploads (`nsgo publish -target android -internal-sharing [-json]`) (#2632).
- Fade `ui` menus, context menus, selects, comboboxes and date pickers out as they close, grow popovers in and fade tooltips, unless the system reduces motion, and ease `ui.Button`'s hover and press (#3414 by @Heyana).
- Give `base.Select`, `base.Combobox` and `base.DatePicker` a popup's `StartingStyle` and `EndingStyle`, as `base.Popover`'s (#3414 by @Heyana).
- Add `nsgo shader` to precompile Kage and WGSL shaders into compact binary IR (`.nsgoir`) loaded via `core.LoadShaderIR`/`core.MustLoadShaderIR` and `gpu.LoadShaderIR`/`gpu.MustLoadShaderIR`, and automatically omit runtime Kage parsing (`nsgo_nokage`) from release builds that do not compile Kage source so web builds do not link `go/parser`, `go/ast` or `go/scanner` (#2919).
- Publish App Clip default experiences (action, per-locale subtitle and 1800×1200 header image) and optional advanced experiences from `store/` listings with `nsgo publish -store appstore`, idempotently and with pre-flight image validation (#2640).
- Sync App Store Connect in-app purchases, subscription groups, subscriptions, pricing, offers, review screenshots, and review submission items from `store/products.yaml` with `nsgo publish` (including `-dry-run` diffs and `-storekit` export) (#2629).
- Add `nsgo publish games` to validate and idempotently sync Game Center and Google Play Games Services achievements, leaderboards and Game Center leaderboard sets from a single `store/games.yaml` file, with `-dry-run` and App Store release staging (#2639).
- Add `-json` machine-readable output (`schema_version: 1`) and documented CI exit codes `0`–`7` to `nsgo publish` store commands for Google Play, App Store Connect and store listings (#2622).
- Validate store listing screenshots, graphics and previews for dimensions, orientation, format, color space, alpha channels, duration, frame rate and file size before uploading, print per-set media plans on `nsgo publish -dry-run`, and incrementally sync App Store Connect and Google Play media by checksum while preserving order (#2638).
- Submit `.msix` and `.msixbundle` packages, optional store listings, package flights (`-flight`), gradual rollouts (`-rollout`) and dry-run diffs (`-dry-run`) to the Microsoft Store through Partner Center with `nsgo publish -store microsoft` (#2693).
- Add `nsgo publish reports` to download decompressed sales, finance, statistics and analytics reports from App Store Connect and Google Play Cloud Storage buckets (#2636).
- List, filter, and reply to App Store Connect and Google Play customer reviews, and delete App Store Connect replies, with `nsgo publish reviews` (#2635).
- Add read-only `nsgo publish status` for App Store Connect and Google Play with `-watch`, `-until`, `-timeout` and `-json` output (#2623).
- Add `nsgo publish -store steam` to generate SteamPipe app and depot VDFs from `steam.app_id` and `steam.depots`, fetch `steamcmd` if missing, upload `-channel steam` desktop depots with `STEAM_USERNAME` and optional `STEAM_CONFIG_VDF`, and set non-default branches live with `-branch` and `-live` (#2691).
- Distribute uploaded iOS and macOS builds in TestFlight from `nsgo publish ios|macos` with beta groups, individual testers, declarative group/tester sync, localized What to Test notes, export compliance answers, Beta App Review submission and `-dry-run` (#2618).
- Add `nsgo publish vitals` to report post-release Google Play crash/ANR rates and error clusters and App Store Connect performance metrics, diagnostic signatures and TestFlight crash/feedback counts, gate CI with exit code 7 against flag or `store.vitals` thresholds, watch releases with optional `-on-breach halt|pause` rollout stopping, and upload native debug symbols (`nativeCode`) with Google Play App Bundle releases (#2634).
- Filter app resources copied into macOS Quick Look preview and thumbnail extensions via `quicklook.resources` and `quicklook_thumbnail.resources` globs (or `resources: []` for none) in `nsgo.yaml` (#3653).
- Add `Ref.ScrollBy`, which moves a `Scroll` or `List` by a delta without stopping a drag or glide in flight, as `ScrollTo` does, and keep a mini game's fling going when content is anchored (#3397 by @oneo-me).
- Let rich editor plugins customize the plain text of a copied or cut selection (by @XiaoMengXinX).
- Add `core.Input.OnTextCommand` and forward macOS Cocoa text-editing commands (including standard Emacs bindings and custom `DefaultKeyBinding.dict` selectors) from `base/richeditor`'s hidden input sink (#3248 by @iFwu).
- `Input.OnCaretDrag` takes a keyboard's caret control, iOS's space bar trackpad, rather than letting the field move its own selection, so an editor that draws its own text moves its caret through its own lines; the headless `nsgotest` drives it with `DragCaret` (#3487 by @XiaoMengXinX).
- Add package `screencapture` to list displays and other apps' windows, stream BGRA frames (`Frames`) and record H.264/HEVC `.mov` or `.mp4` files (`Record`) on macOS 14+ through ScreenCaptureKit and `AVAssetWriter`, with `ErrUnsupported` elsewhere and a headless per-app fake in `nsgotest` (#2831).
- Add the app's own items to the native selection menu of a selectable `core.View` on iOS, iPadOS and macOS with `SelectionActions` or `SelectionActionsFunc`, each a `Name` and a `Label`, and receive the chosen one in `OnSelectionAction`; tests choose them with `nsgotest.App.SelectionAction` (#3251 by @iFwu).
- Report `core.TextSelection.FocusBounds`, the caret where the user's selection ends, to anchor actions beside it (#3249 by @iFwu).
- Add the `server-todolist` module template, a to-do list in Go with a gin, GORM and Postgres server of its own, deployed apart from it, which `nsgo init -template 'github.com/nsgo-dev/nsgo#server-todolist'` writes (#3193 by @houko).
- Document local pure-Go SQLite with GORM (`ncruces/go-sqlite3/gormlite`) in `docs/public/en/files.md`, `skills/nsgo/SKILL.md` and `docs/roadmap.md`, backed by an isolated nested test fixture in `internal/testhost/testdata/sqlite` (#3186).
- Change a submenu's text while it is open with `ui.Submenu.TextFunc` (and `base.Submenu.LabelFunc`), and keep it open when the row holding it renders again with `Key` (#3374 by @houko).
- Add `base.SwipeActions` and `ui.SwipeActions` for leading and trailing row swipe actions with full-swipe destructive commit, VoiceOver/TalkBack custom accessibility actions, context-menu fallback, and `nsgotest.App.SwipeAction` (#2715).
- Add `ui.ShellTab.OnPress`, `ui.ShellTab.Variant` (`ui.ShellTabAccent`), `ui.ShellTab.Label`/`LabelFunc` and `ui.ShellTab.SectionTestID` so a `ui.TabShell` bar can hold action buttons alongside section tabs, and add `mobile.TabBarItem.TestID` for system tab bar item identifiers (#3226).
- Add the `desktop` module template, which `nsgo init -template desktop` writes: a sidebar of items beside a detail pane in `ui.SidebarShell`, which keeps its width and whether it shows, an application menu with shortcuts, and a command that opens an item in a window of its own (#3235 by @houko).
- Add the `fetch` module template, which `nsgo init -template fetch` writes: a search of GitHub's repositories through its public JSON API over `net/http`, with a spinner, the results, a line when none match and the error with a retry, GitHub's rate limit included, and tests that swap the HTTP client's transport for canned answers so they never touch the network (#3234 by @houko).
- Add the `notes` module template, an offline notes app with a list, an editor page and notes the device keeps across restarts, which `nsgo init -template notes` writes (#3232 by @houko).
- Add the `tabs` module template, the shape of a phone app: a tab bar with Home, Saved and Settings, the system's on iOS and Android, each tab keeping its own stack of pages, and the selected tab, saved articles and a setting kept across launches, which `nsgo init -template tabs` writes (#3233 by @houko).
- Export `KeyModes`, `EncodeKey`, `Terminal.EncodeKey` and `Terminal.SendKey` in `base/terminal` to encode and send named keystrokes with explicit or live terminal modes (#3055 by @houko).
- Add `Options.OnOutput`, `Options.OnDir`, `Terminal.Reset`, `Terminal.AltScreen`, `Terminal.VT`, `Terminal.Modes` (and `Modes.KeyModes`), `Ref.ScrollToTop`, `Ref.ScrollToBottom`, `Ref.ScrollLines`, `Ref.ScrollPages` and matching scroll `Action` values to `base/terminal` (#3345 by @houko).
- Expose OSC 133 command marks and scrollback navigation (`Options.OnCommandMark`, `CommandMark`, `Terminal.CommandMarks`, `Terminal.PreviousCommandMark`, `Terminal.NextCommandMark`, and matching `Action` values), link hover highlight control (`View.NoLinkHighlight`), macOS Option-as-Meta encoding (`View.OptionAsMeta`), and explicit mounted-view PTY grid sizing (`View.Cols`, `View.Rows`, `Ref.SetGridSize`) on `base/terminal` and `ui/terminal` (#3310).
- Add `View.OnOpenLink` and `Link` (carrying `URL`, resolved `Path`, and 1-based `Line` and `Column` parsed from trailing `:line[:col]` suffixes) on `base/terminal` and `ui/terminal` to intercept or handle modifier-click link activation before falling back to `Scope.OpenFile` or `Scope.OpenURL` (#2982).
- `base/terminal`: expose `Terminal.Pid()` to read the spawned PTY child process ID (#3559).
- Support case-sensitive, regular-expression, and whole-word search in `base/terminal` via `SearchOptions` and `Terminal.SearchWith` (#3483).
- Add `Terminal.SetCursorBlink` in `base/terminal` to toggle cursor blinking on a running terminal (#3482).
- Add `-v` (and honor forwarded `-- -v` headless) to `nsgo test` to print log output and stdout of passing and skipped tests and benchmarks under their result lines (#2850).
- Name a script's lines in DevTools and traces for any script runtime that registers them with `core.RegisterScriptSite`, follow `nsgo dev`'s server from code with `core.DevFetch`, read `core.ImageScaleValues`, run a test's own work on its goroutine with `nsgotest.App.PostTest` and write a test's trace with `nsgotest.Trace`, so a script runtime, such as nsgo-tsx's, builds on NSGo's public API alone (#3154).
- Add package `updater/updatekey`, the text form of the keys that sign an app's updates, which `nsgo keygen` prints and `updates.key` and `NSGO_UPDATES_KEY` hold (#3156 by @oneo-me).
- Add `project.Config.VersionCode`, a build's number as Android's `versionCode` gives it (#3156 by @oneo-me).
- Say whether release channels apply to this copy with `updater.Capability.Channels`, so an app offers a channel choice only where `SetChannel` takes effect (#3217 by @houko).
- Add release channels to the updater: `updater.SetChannel` and `updater.Status(cx).Channel` opt a user into a stream such as beta, which Sparkle allows through its delegate, Linux and Android honour by skipping other channels' `sparkle:channel` items, and Windows reads from its own `appcast-<target>-<channel>.xml`, and `nsgo build -release-channel` writes them (#2983 by @houko).
- Roll direct releases out in phases with `nsgo build -phased-rollout 24h`, which writes `sparkle:phasedRolloutInterval`, and which Linux and Android now apply to background checks as Sparkle does on macOS (#2983 by @houko).
- Pace automatic update checks with `updates.interval` in `nsgo.yaml`, an hour at least and a day by default, for Sparkle, WinSparkle and `updater.CheckDaily` (#2983 by @houko).
- `core.View.ScrollTarget` hands scrolls that start over an overlapping sibling view to a named `core.Scroll` or `core.List` while keeping presses on the overlay working, supported on macOS, Windows, Linux and Android (#2610).
- Allow void `@fragment` entry points for depth-only alpha-discard pipelines across all shader backends and `GPUSoftwareDevice`, omitting synthetic default color targets on WebGPU when `Targets` is empty and `DepthStencil` is set (#3290).
- Report full-screen availability with `desktop.CanFullScreen` (`document.fullscreenEnabled` on the web) and surface full-screen and orientation lock failures through `desktop.OnFullScreenError` (`ErrFullScreenNotAllowed`, `ErrFullScreenUnsupported`) and `core.Scope.OnOrientationError` (`ErrOrientationNotAllowed`, `ErrOrientationUnsupported`) (#2690).
- Expose logical CPU core count (`core.Env.HardwareConcurrency`) and approximate physical RAM (`core.Env.DeviceMemoryGB`) across native and web targets, and GPU adapter identity (`gpu.DeviceCapabilities.Adapter`, `gpu.Device.Adapter`) across WebGPU, WebGL 2, Metal, Direct3D 11, OpenGL and Android GLES (#2690).
- Add `web.head` in `nsgo.yaml` to insert validated `<script>`, `<meta>` and `<link>` tags at the start of `<head>` before the web loader in release and dev builds (#2689).
- Allow `web.offline` in `nsgo.yaml` to take `precache` globs and `runtime: cache-first` so only core files and matching resources download during service worker install while other verified assets cache on first fetch (#2689).
- Write static page description, canonical URL, Open Graph and Twitter card metadata into web `index.html` from `web.url`, `web.description`, `web.image` and `web.locale` in `nsgo.yaml`, validated by `nsgo check` (#2893).
- Preload the WebAssembly module and loader in web builds, ship client-decoded `.wasm.gzip`/`.wasm.brotli` copies (`web.compress` in `nsgo.yaml`, default `gzip`) for static hosts without `Content-Encoding` negotiation, and expose loader startup marks via `web.LoadTimings()` (#2688).
- Add `core.WebView.DataStore` for named persistent web view profiles and `core.WebView.Proxy` (`core.WebProxy`) for per-store HTTP, HTTPS and SOCKS5 proxies on macOS 14+, iOS 17+, Windows and Linux, together with `Scope.SetWebCookiesIn`, `WebCookieFilter.DataStore`, `Scope.ClearWebsiteDataIn` and `Scope.DeleteWebsiteDataStore` (#2985).
- Add `Ref.Snapshot`, which renders a `WebView`'s page to a PNG, its viewport or with `WebSnapshot.FullPage` its whole document, through the platform's web view rather than the window's pixels, on macOS, iOS, Windows, Linux and Android (viewport only), answering `CodeUnavailable` elsewhere (#2984 by @houko).
- Add `WebView.Subresources`, which lets a web view's pages load only the hosts and schemes a `core.WebSubresources` allows, refusing other scripts, images, `fetch`, WebSockets and frames as they start, on macOS, iOS, Linux, Windows and Android, and for HTML sources on the web, while Windows and Android always load `data:` and `blob:` URLs, which raise no request to refuse there; `nsgotest`'s `WebConfig` reports it (#3027 by @houko).
- Give a web view's page trusted secondary, middle and double clicks, modifier keys with clicks and keys, pointer moves, drags and the wheel through `Ref.SendInput` (`WebClick`'s `Button`, `Clicks` and `Modifiers`, `WebKey`'s `Modifiers`, `WebMove`, `WebDown`, `WebUp` and `WebWheel`) on macOS, Windows and Linux, and modifier keys and drags on iOS, with `Env.CanSendWebInput` saying which input a platform gives and any other logged instead of dropped silently (#2986 by @houko).
- Add `Window.PortalParent` and `desktop.PortalParent` returning `x11:<xid>` on X11 and an xdg-foreign `wayland:<handle>` on Wayland for XDG desktop portal requests (#2869).
- `windows.before_uninstall` in `nsgo.yaml`, the arguments the Windows uninstaller runs the installed app with before it removes anything, such as `[--restore]` (#3714).
- Publish Now Playing metadata, artwork, and media commands through Windows System Media Transport Controls (#3267 by @henry-wm).
- Cache decoded static `CGImage` instances in an LRU memory cache for Apple `ImageView` recycling, honoring `SetImageCacheLimit` and avoiding redundant `ImageIO` decodes and blank flashes on macOS, iOS, tvOS, and watchOS (by @Heyana).
- `gpu/apple`: pool shared staging `MTLBuffer` chunks across frames for `GPUOpWriteBuffer` and `GPUOpWriteTexture` uploads instead of allocating a new `MTLBuffer` per write (#3572).
- Draw macOS and iOS text selection highlights and inline span backgrounds in ordered vector `CAShapeLayer` sublayers below glyphs so dragging a selection no longer re-rasterizes text `contentLayer`s (#3701 by @iFwu).
- Pin macOS and iOS text `contentLayer` backing stores to 8-bit `kCAContentsFormatRGBA8Uint` so sRGB text layers do not promote to 16-bit half-float on wide-gamut displays (#3683 by @iFwu).
- Cache `Drawing.TextMetrics` and `Scope.MeasureText` in a bounded two-generation cache across canvas redraws (cleared on `FontsChanged`) and pool `ApproxLayout` in `ApproxTextEngine` so repeated text measurements allocate nothing (#2849).
- Defer native view creation and pacing for `DisplayNone` subtrees until they first become visible while keeping their Go nodes, reactive graph, refs and deferred scroll/selection state intact (#3540 by @oneo-me).
- Have `nsgo dev` start Postgres and `cmd/server` beside the `server-todolist` app, which calls that server (#3206 by @houko).
- Reuse `Drawing.Vertices` across `Drawing.Reset()` in `DrawVertices` so steady-state mesh recording allocates nothing (#3287).
- Speed up `Each` updates that keep its rows' order, by skipping the relayout of every row, and taking elements out of large parents (#3352 by @oneo-me).
- Commit and lay out with far fewer allocations, and send a text whose content changes alone without walking the tree, several times faster on large views (#3302 by @oneo-me).
- Reload decoded images on Apple targets when an image view shrinks well below its decoded size (#3291 by @Heyana).
- Defer expensive hardware, framework and IPC environment probes (camera discovery, Metal/D3DCompile/OpenGL GPU checks, StoreKit/GameKit/QuickLookUI/UserNotifications/CoreHaptics/iCloud, WinRT Speech/SMTC/XAudio2/DNS-SD, GStreamer/D-Bus portals, IOKit battery and SystemConfiguration device identity) until first read across macOS, iOS, Windows and Linux, and defer Apple `ImageIO`/HDR color spaces, Carbon input-source observation and cached `dlopen` loading to speed up cold startup.
- Write NSGo's module templates at the `nsgo` tool's own version, or `main`'s for a development build, rather than the latest release, also for `github.com/nsgo-dev/nsgo#<name>` without a version (#3199 by @houko).
- Link a service's handling into macOS and iOS apps only when they call it, an Access's checks, a tray icon's menus, canvas shading and restarting only with their calls, and none-channel releases without self-updaters, taking `examples/hello`'s macOS executable from 12.4 to 11.0 MB.
- Keep GTK's client-side frame, with its rounded corners, shadow and edge resizing, around a window whose title bar is hidden on Linux, and draw NSGo's minimize, maximize and close buttons in it as on Windows, honoring `WindowControls.Hidden` and `Style` (#3335 by @oneo-me).
- Clip oversized macOS text `contentLayer` backing stores (> 2048×2048 px or > 4096 px on either side) to a padded viewport slice with 128 pt scroll hysteresis (#3702 by @iFwu).
- Replace reflective `objc.ID.Send` calls on macOS scroll, hit-testing, cursor/tracking, and mount/layout hot paths with pre-bound `apple.Msg*` / `objc_msgSend` trampolines (#3316 by @Heyana).
- Improve release tree-shaking across macOS, iOS, Windows, Linux, Android and web by fixing `cmd/nsgo` feature detection to ignore third-party and framework-internal packages and adding release opt-out tags for unused CSS Grid, code scanning, button busy indicators, embedded host bridges, loopback auth sessions, speech synthesis, WebViews, Liquid Glass and pure-Go image decoders, decoupling `core` overlay/modal/nav/access/SVG hooks and `ui.Button` busy content, installing `imageload.HTTP` lazily instead of in `init()`, adding `AlertEnabler` and `TrayEnabler`, replacing `archive/zip` on Android with a read-only ZIP index, removing `encoding/json`/`net`/`crypto/fips140` from Linux, Windows and Android base paths, and gating `updates` under `nsgo_noupdates`.
- Rasterize concurrent `nsgotest.Render` and `Scope.RenderDrawing` calls on Apple platforms in parallel, with only translucent solid colors, shadows and operators other than source-over taking turns, and composite a gradient under a shadow through a layer of its path's bounds rather than the whole canvas (#3182 by @oneo-me).
- Draw `ui` popup surfaces (`Menu`, `ContextMenu`, `Popover`, `HoverCard`, `Select`, `Combobox`, `DatePicker`, `SuggestList`, `ColorWell`, `ui/chat` popovers, `ui/editor` completions and `ui/terminal` menus) on an opaque `Surface` background so popups rendered outside their window stay solid, and use macOS's behind-window system menu material (`core.BackdropRegular`) in overlay panels on macOS.
- A rich editor's hidden input holds the document's text while it has the focus, so tests that find the editor's text with `text:` scope it to `id:rich-editor-content` (#3487 by @XiaoMengXinX).
- Run the `server-todolist` app's API in its own process on SQLite under `nsgo dev` when no `SERVER_URL` reaches it, as under `nsgo dev -services=false` (#3204 by @houko).
- Let the platform play the plain `SidebarShell`'s slide, laying the content out once per toggle instead of every frame, its title gliding to its place after the toggle (#3254 by @iFwu).
- Shade vertices on every core in software GPU rendering and `nsgotest`, with the same pixels as before, so small frames with many draws render faster (#3387).
- Reuse a persistent raster worker pool, triangle batch, and per-worker shading contexts across draws on the software GPU device, eliminating steady-state per-draw raster allocations and goroutine startups (#3385 by @houko).
- Shade each vertex of an indexed or strip draw once per instance in software GPU rendering and `nsgotest`, reusing it for every triangle that shares it, with the same pixels as before, so 3D meshes render several times faster (#3553).
- Speed up `nsgo` compilation, dev hot reloads and checks by decoupling `cmd/nsgo` from `core`, caching license classification, catalog checks, `go env` and `actool` lookups, unifying `go list` passes, optimizing generated i18n catalogs, and parallelizing universal builds and host checks (by @oneo-me).
- Upgrade `textview.RepairStreaming` to run in linear time with iterative trailing-marker stripping, unfinished task-box holding, half-typed closer completion (`**bold*`, `~~del~`, `` ``b`c` ``, `\[1\`), trailing `[text]` handling, and escaped-pipe table header repair.
- Cache settled 256-line and 16-line span chunks in streaming `TextView` code blocks, keep `CodeBlockActions` mounted across streamed updates (reading the latest code on press), and share cached `[]Highlight` slices in `base/textview/highlight`.
- Render `core.SVG` (`Icon`, `SVGView`, `Drawing.DrawSVG` and `Drawing.DrawSVGIn`) natively through the browser on the web so web builds using SVG icons no longer link `encoding/xml` or the Go SVG parser (#2923).

#### Bug fixes

- Return Android downloads with an error instead of hanging when the runtime pipe disconnects (#3464 by @Laotree).
- Return Android directory operations with an error instead of hanging when the runtime disconnects (#3285 by @henry-wm).
- Keep an Android keyboard's held backspace repeating when a focused editor updates its input value.
- Keep Android IME composition active across single-line `InputField` reconfigures, avoiding repeated `setSingleLine(true)` calls after clearing filters that triggered `setText(getText())` on Android 17 (#3303 by @XiaoMengXinX).
- Forward drags from an overlay to its `View.ScrollTarget` on Android (#2610 by @XiaoMengXinX).
- Android: wake pending secret keystore requests instead of hanging when the runtime pipe closes (#3461 by @Laotree).
- Allow long-press selection in Android text containing links (by @XiaoMengXinX).
- Report an Android test as it ran, not as a failure, when the device's log hands its result line over after the exit mark that ended the stream, as it does for a test that skips on a loaded runner (#3174).
- Copy Android target test screenshots from the app's private cache directory with `adb exec-out run-as` instead of streaming base64 chunks through `logcat`, avoiding dropped chunks on large high-DPI screenshots (#3449).
- Cap animated image decoded frame memory on Apple platforms to 48 MiB, falling back to the first still frame for larger animations (#3458 by @Heyana).
- Report `audio.Player`'s `OnEnd` on macOS and iOS when a seek lands at or reaches the end before the seek completion handler runs (#3298 by @henry-wm).
- Avoid re-binding unchanged Metal bind groups and eliminate per-draw allocations and reflection in Apple GPU render passes (#3646).
- Diff Apple text selection ranges through a dedicated `SelectionSync` tracker instead of clearing and redrawing unchanged views on every batch or drag, fixing backing-array aliasing across `selection.list()` (#3680 by @iFwu).
- Apple canvas: keep existing `UIAccessibilityElement` / `NSAccessibilityElement` instances when a `Canvas` redraws with unchanged `CanvasNode`s (#3319).
- Compute truncated-line span backgrounds, strikethroughs, underlines, and inline attachments on macOS and iOS from visible glyph runs rather than dropped character offsets (#3246 by @iFwu).
- Split `ApproxTextEngine` line height into ascent, descent, and symmetric half-leading so inline attachments extending below the baseline do not inflate single-line height in headless layouts (#3679 by @iFwu).
- Keep audio crossfades at equal power and hold the outgoing gain when the next track stalls (#3396).
- Keep dev automation working when an app checks notification permission at startup (#3304 by @J4ck1e2000).
- Keep shaders linked in release builds when an app uses `chat.EffortPicker`, and degrade `chat.EffortPicker` to a static pill bar without panicking in `nsgo_noshader` builds (#3538, #3539 by @oneo-me).
- Cancel a pan in progress when its window loses the focus on macOS and Linux (#3265 by @abenoharukas).
- Rotate cached pixel frames in place on canvas cache hits on Apple, Windows, Linux, and Web instead of reallocating the cache slice (#2845).
- Update `nsgo` CLI progress spinners in place with single-write synchronized ANSI updates and width clipping to eliminate flicker on Windows and other terminals (#3651).
- Keep the turn read in place as older turns arrive at a transcript's very top or in a scroll view's inset, let a reveal in the same commit decide where a `Scroll` with `AnchorContent` stands, and have `Conversation` ask for older turns again when a page leaves its transcript near the start or still fitting (#2973 by @houko).
- Ease mouse-wheel turns in Linux scroll views over 300 ms, as on Windows, instead of jumping a notch at once; touchpads and reduced motion stay direct (by @Moraxyc).
- Dim desktop `ui.Dialog` backdrops more strongly in dark themes via `ui.FinOf(cx).Scrim()` (#3058).
- Let a `KeyAuto` binding or `MenuAuto` item of a shifted or alt command chord such as `mod+shift+a` fire while a text input has the focus, keeping redo and paste and match style for the input (#3196 by @houko).
- Keep a file picker whose app set no loader out of a load nothing ends, rather than spinning for good (#3183 by @Laotree).
- Give `ui.FormSection` hairlines between the rows a `core.Catch`, `core.Presence`, `core.PresenceOf` or `core.Suspense` renders and none for one that renders nothing, and none for a `core.Each` row that renders nothing (#2975 by @houko).
- Execute `gpu.Encoder` and `gpu.Frame` buffer and texture copies in recorded order relative to render and compute passes across software and native GPU backends (#3286).
- Return per-texel allocation estimates from `gpu.TextureFormat.ByteSize` for depth and stencil formats instead of 0 (#3106).
- Link only the target platform's GPU shader translators in `gpu` app builds (keeping MSL and HLSL out of web builds) while keeping all four translators under `nsgo test` (`nsgocheck`/`nsgotest`) and `nsgo_allshaders` (#2920).
- `gpu`: log deduplicated `SetPipeline` attachment-mismatch refusals as warnings in non-release builds when `ViewProps.OnError` is nil (#3569).
- Keep the buffers and textures a `gpu.View` creates in `OnFrame` and `OnResume` alive when its window gains or loses the focus (#3265 by @abenoharukas).
- Honor `nsgo test -timeout` on headless runs (#3307 by @J4ck1e2000).
- Update held key names and physical positions together on each press or release (#3240 by @J4ck1e2000).
- Make an app `nsgo init` writes from a module template into an existing module build and run with `nsgo dev`, importing its own packages by their path in that module and adding with `go get` the modules it imports that `go.mod` lacks, such as `server-todolist`'s gin and GORM, and vendoring them in a vendored module, without tidying the rest (#3231 by @houko).
- Refuse an `nsgo init` template name no NSGo Game template can have, such as one with an underscore or a leading digit, as no template before downloading anything (#3231 by @houko).
- Require NSGo at the version `nsgo init -template <name>@<version>` names for one of its own templates, rather than the running nsgo's, which may not read the `nsgo.yaml` the template writes, and keep that `nsgo.yaml`'s plugins as tools when the running nsgo lacks some of its fields (#3213 by @houko).
- Keep a vertical scroll view from scrolling sideways, on iOS around a narrow field or wide content, and an input's text from growing the scroll view around it (#3242 by @Heyana).
- Align `Scope.RequestOrientation`'s `OrientationLandscapeLeft` and `OrientationLandscapeRight` on Android and the web with iOS's `UIInterfaceOrientation` convention (#2696).
- Report an engine fault on iOS with its own message instead of crashing the app in the UIKit backend, which looked up the root of the empty batch the engine sends as it stops (#3343).
- Install physical iPhone tests (`nsgo test -target ios`) under a `.nsgotest` bundle identity, uninstall the test build when the run finishes, and show a notice instead of running tests if an iOS test build is launched from the home screen (#2832).
- Keep UIKit input `tintColor` opaque and visible on iOS/iPadOS (including `base/richeditor`'s hidden sink and transparent `SelectionColor` configs) so the hardware-keyboard IME candidate capsule remains readable (#3698 by @iFwu).
- Keep an active iOS/iPadOS scene's window and view tree attached when UIKit discards its restored scene session while the scene is still showing (#3245 by @iFwu).
- Let an iOS pager take a horizontal drag when its zoomable child cannot scroll in that direction (#3169).
- Deliver iOS pan gesture phases from UIKit's target-action and cancel active pans on recognizer reset so competing scroll views or system gestures cannot leave `PanValues` stranded (#3334 by @XiaoMengXinX).
- Update iOS `UITabBarItem` `accessibilityLabel` alongside its title when tab bar items are created or retitled in place (#2712).
- Keep a physical iPhone awake while `nsgo test -target ios` runs its tests, so Auto-Lock no longer locks it and suspends the test host mid-test (#3419).
- Keep the focused terminal's keys working when the app rebinds its shortcuts (#3230 by @J4ck1e2000).
- Keep saved `nsgotest` canvas drawings valid across redraws (#3173 by @J4ck1e2000).
- Deliver existing directories (and local `file://` folder URLs) passed as launch arguments to `desktop.OnOpenFiles` by default so `folders: true` file types work without a custom `nsgo.LaunchFiles` parser (#3690 by @houko).
- `cmd/nsgo`: recognize SPDX `MIT-0` ("MIT No Attribution") license texts during third-party license collection (#3568).
- Report `audio.Player`'s `OnEnd` on Linux when a playing player seeks to or past its end (#3400).
- Fall back from headless OpenGL on Linux hosts that have libepoxy but no libEGL or OpenGL library, such as stock CI images, instead of aborting the process, and keep OpenGL ES where only libGLESv2 is installed (#3659 by @houko).
- Stop a debug build of GTK on Linux from warning that it allocates views without measuring them, once per ancestor each time a view mounts, unmounts or changes focusability (by @Moraxyc).
- Stop a pointer on Linux and Windows from reaching views behind a modal (by @Aleksanaa).
- Tell the side a compositor flipped a popup to on Linux right, which read a popup flipped to the right as on the left (by @Aleksanaa).
- Hide a multiline input's placeholder on Linux while an input method composes text in it (by @Aleksanaa).
- Keep a touchpad or touchscreen glide and a finger's drag going from where they were when rows land above an anchored `Scroll` on Linux and Windows, instead of jumping back, and stop the glide at the content's new edges (#3391).
- Preserve the literal plus key in keyboard shortcuts and their labels (#3275 by @J4ck1e2000).
- Localize named key word labels (`space` on every platform, and `enter`, `escape`, `tab`, `backspace`, `delete`, `home`, `end`, `pageup` and `pagedown` outside Apple's glyph forms) in `core.KeyLabel` and `cx.KeyLabel` through `desktop/locales` (#2933 by @houko).
- Report no long press on iOS and Android for a touch that has moved away from where it landed, such as a drag a touch responder holds inside a view with `OnLongPress` (#3404 by @XiaoMengXinX).
- Animate `Ref.ScrollTo` and `Ref.ScrollToEnd` on a multiline `Input` on macOS when the app asks, as on iOS and the web (#3228 by @Laotree).
- Enforce single-instance handoff and deliver command-line files and links on direct macOS executable launches, honoring `nsgo.InstanceKey` and `nsgo.LaunchFiles` while keeping `nsgo dev` and test hosts independent (#3691 by @houko).
- Report downloads on macOS to an `OnDownloadUpdate` registered as an app starts, which heard none of them (#3331 by @houko).
- Hold macOS `FrameAt` callbacks and keep full display refresh rate while earlier over-budget mount batches wait to drain (#3682 by @iFwu).
- Swell the interactive Liquid Glass of a view that clips its children on macOS under a press one of them takes, as under a press on the view itself, while the child keeps its press (#3252 by @iFwu).
- Stop a macOS view from staying hovered after the pointer leaves it when it stopped hearing hovers while the pointer was over it, such as a button whose selected style has no hover style.
- Handle paste, `PasteBehavior`, and live `Masked` toggles cleanly on masked single-line text inputs on macOS and iOS (#3244 by @iFwu).
- Fall back to Core Animation layer rendering for `Scope.Capture` on macOS when a window or `NoActivate` panel is hidden, placed off screen, or rejected by ScreenCaptureKit, so apps can capture views without activating (#3664 by @houko).
- Release macOS text and canvas backing stores when they scroll out of view and redraw them on return (#3675 by @iFwu).
- Wake the macOS engine via `Dispatch` instead of `DispatchBeforeFrame` when scroll events occur during a tick whose `FrameAt` is held for waiting batches (#3689 by @iFwu).
- Disable implicit `AVPlayerLayer` resize animations and synchronize `Video.Layout` during macOS view placement so video frames stay locked to their container bounds while resizing (@Heyana).
- Deliver hover styles, tooltips, and pointer enter, move and leave events on macOS windows for views drawn outside a zero-sized ancestor frame (#3243 by @iFwu).
- Application menu editing roles with `OnSelect` now register their shortcuts on Windows and Linux (and in `nsgotest` headless), routing presses to the focused input or web view first and falling back to `OnSelect` when none takes the action (#3599).
- Keep a mini game running when the host calls an audio player's listeners from within play or pause, as WeChat DevTools does; resuming a player used to deadlock the Go program (#3184 by @houko).
- Keep the controls on titled iOS navigation pages reachable by VoiceOver (#2700 by @J4ck1e2000).
- Leave a drag on Android to a scroll view under the touch that can still scroll the way it moves, before a pan around it activates, so a horizontal row inside pages swiped with `PanValues` scrolls first. A `NoScroll` scroll view reports that it cannot scroll (#3486 by @XiaoMengXinX).
- Capture real pixels from `ExcludeFromCapture` windows and panels in `nsgotest` target screenshots on macOS and Windows while keeping `Scope.Capture` exclusion and shipped-app capture exclusion intact (#2879).
- `nsgotest`'s `ChoosePopup` and `ClosePopup` act on a context menu shown by a panel or another window beside the main one on macOS, Windows and Linux targets, and one left open is cancelled as its test ends (#3700 by @oneo-me).
- Stop a press on an overlay popup's empty space from reaching the views behind it on Linux and Windows, and focus an `Input` pressed inside a popup on Linux (by @Aleksanaa).
- Stop Windows from waking on every display frame for low-rate animations like an idle terminal's blinking cursor (#3322 by @mengzhuo).
- Preserve an explicit `desktop.SetWindowFrame` (with `Move: true`) applied to a panel before `Show()` instead of re-placing it inside the visible frame (#2839).
- Preserve platform appearance, capabilities and other test overrides when `App.SetVerticalBarEdge` changes the edge on a target (#3134 by @J4ck1e2000).
- Catch app cgo files and the nonfunctional SQLite stub before building for desktop or Android arm64 (#3258 by @J4ck1e2000).
- Focus a rich editor inside a confined view on the first press or long press.
- Keep `base/richeditor`'s hidden input sink alive across continuous voice dictation past 256 bytes and skip re-applying iOS input text attributes and keyboard traits when only `InputConfig.Content` changes (#3247 by @iFwu).
- macOS reports an input's selection after the edit that moves it, and no longer reports the caret where setting the input's text leaves it, so a selection the app sets with the text holds (#3487 by @XiaoMengXinX).
- Preserve later paragraphs, multi-line code blocks and inline formatting when typing in a rich editor on Windows and iOS (#3487 by @XiaoMengXinX).
- Draw the stem of the rich editor's touch selection handles and take a touch a little beyond each one (#3403 by @XiaoMengXinX).
- Keep the rich editor's touch selection when a handle's drag ends as a tap of the content, when a later touch scrolls the page, and when the content moves under a long press held still (#3403 by @XiaoMengXinX).
- Focus the rich editor at the selection a press makes, so a page around it no longer scrolls to the caret it left (#3403 by @XiaoMengXinX).
- Move the rich editor's caret one line at a time across paragraph spacing and soft wraps.
- Stop a `Scroll` with `AnchorContent` from scrolling itself in an endless loop, drifting by a fraction of a point, at a fractional pixel ratio such as 150% scaling (#3332).
- Keep `Scroll.AnchorContent` from anchoring on a view past the end of the viewport, which scrolled a virtual list past its start when its rows replaced the spacer that stood for them (by @Moraxyc).
- Clear a selection area's selection when the app focuses an input, and hide its edit menu before a pointer's secondary click opens the app's context menu, on iOS and iPadOS (#3251 by @iFwu).
- Reduce memory allocations when software-rendered shaders use local structs or arrays (#3386 by @houko).
- Create storage-buffer pipelines on the software GPU with a pipeline cache attached in Linux builds, which link only GLSL 3.30 and ES 3.00 (#3686 by @houko).
- Evaluate WGSL bitwise complement (`~`) correctly in software GPU rendering and `nsgotest` (#3123 by @J4ck1e2000).
- Draw no extra line above a Markdown table's header row in `ui.TextView` (#3685 by @oneo-me).
- Keep a custom inline image in a text view at the size its source declares instead of stretching it to the text attachment's measurement space (#3225 by @iFwu).
- Parse a line holding only an angle-bracket autolink as the autolink rather than a Type 7 HTML block, which dropped it when HTML was allowed and left it unlinked when HTML was refused (#3224 by @iFwu).
- Keep `base/textview` list items and their surrounding blocks mounted in place as Markdown streams new list items (#3676 by @iFwu).
- Keep `base/textview` table rows and cells mounted in place as Markdown streams (#3697 by @iFwu).
- Apply the tray blur guard on macOS and Windows to any `HideOnBlur` panel shown during a tray icon's primary click, so clicking the icon closes a panel opened from `TrayOptions.OnClick` instead of reopening it (#2875).
- Name the Go line behind a trace's signal writes as `dir/file.go:line` in builds with `-trimpath` too, rather than by its module path (#3356 by @houko).
- Take presses in a view's `HitSlop` where it reaches past its parent on iOS, macOS and Android, which looked only inside the parent's children (#3349).
- `ui.NumberInput`: give the root a minimum width that fits its field, scrub handle and steppers so narrow app widths no longer clip the steppers on touch (#3470 by @houko).
- Warn in `nsgo test -target` when a package runs headless because its tests do not link `github.com/nsgo-dev/nsgo`, naming the package and the blank import that links the test host (#2878).
- Emit `<html lang>`, `manifest.webmanifest` `lang`, `theme_color` / `<meta name="theme-color">` from `launch_screen` when `appearance` is unset, and `web.orientation` in web builds (#2844).
- Press Delete, the arrow keys, Home, End, PageUp, PageDown and single characters through `WebKey` on macOS, which dropped them (#2986 by @houko).
- Allow composed WGSL pipeline shaders up to 256 KiB without raising the 64 KiB limit for view shaders and effects (#3308 by @J4ck1e2000).
- Enable windowless canvas shaders (`DrawShader` and `SetShader`) in `nsgotest.Render` on Windows and Linux (#3447).
- Draw canvas ops that shade with a program in `nsgotest.Render` on macOS, which drew them plain or not at all, and draw them in the first `Scope.RenderDrawing` of a program on macOS and iOS rather than leaving them out (#3378 by @houko).
- Windows: aligned windowless RichEdit `Input` first-line baselines with `Text` by applying half-leading under explicit `LineHeight` and compensating per-font `msftedit.dll` top insets without clipping (#3261)
- Launch the installed app from the Windows installer's "Open app" button while the finish dialog still holds the foreground and grant it foreground activation rights, so its window opens in front (#2944).
- Let a running app quit, its `OnQuit` and `Cleanup` functions included, before the Windows setup or uninstaller ends it (#3714).
- Remove the entry `desktop.SetLaunchAtLogin` made when the Windows uninstaller removes the app (#3714).
- Preserve IME and TSF focus when switching directly between multiple mounted `Input` fields on Windows (#3411).
- Keep a Windows window's resize border invisible after maximizing and restoring it with the title bar hidden, instead of showing the backdrop along its left, bottom and right edges (#3371).
- Report text a TSF input method commits into an `Input` on Windows even before Enter submits it, and hide the placeholder behind its inline composition (by @Moraxyc).
- Windows no longer crashes or drops the drag when a scroll bar is pressed while the window already holds the mouse (#3272 by @ayuayue).
- Prevent selecting a dropdown option from also clicking a button underneath it on Windows (by @wuhiyao).
- Show notifications from an unpackaged Windows app on its first launch, by registering its AppUserModelID at startup, and retry creating the toast notifier after a failure instead of giving up for the session (by @Moraxyc).
- Windows now reports UI Automation providers as server-side (`ProviderOptions_ServerSideProvider`) so `Scope.Announce` notifications and other UIA events reach Narrator and other out-of-process UIA clients (#3485 by @oneo-me).
- Scroll about 100 points a mouse-wheel notch on Windows, as browsers do, and follow the lines a notch scrolls in the system's mouse settings (#3383).

</details>
# Changelog

## [0.8.0] - 2026-12-28

NSGo 0.8.0 unifies semantic theme colors into `core.Color`, adds three-column `SplitView` navigation, rich-editor toolbars and whole-document screen-reader support, compressed/CUDA GPU textures, and pure-Go DMG packaging, and includes breaking API changes listed below.

### Highlights

- **Semantic theme colors.** Widen `core.Color` to `uint64` carrying theme tokens, `currentColor`, and `color-mix()` on `Style` and `Canvas`, with `geometry` value types and `HStack`/`VStack`/`ZStack`. (#5162, #5164, #5190, #5242 by @oneo-me)
- **SplitView and rich-editor UX.** Add three-column `SplitView` (Liquid Glass on iOS), `richeditor` toolbars, `Details`, and block drag handles, and read whole documents to screen readers. (#4813, #5030, #5041, #5250, #5293, #5810, #5812 by @oneo-me)
- **GPU compute, compressed/CUDA textures, and present modes.** Add `gpu.NewComputeRenderer`, BC/BC6H/ETC2/ASTC/KTX2 and `ExternalCUDA` textures, `gpu.Waker`, and mailbox/immediate present. (#2296, #5405, #5487, #5636, #5910, #5918, #6018 by @oneo-me, @houko)
- **Pure-Go DMG, SVG icons, delta patches, and `nsgo serve`.** Build mountless macOS DMGs and `icon.svg` assets in Go, package external builds, serve web builds, and ship binary update patches. (#4936, #5055, #5275, #5319, #5669 by @oneo-me, @Moraxyc)

### Breaking

- Widen `core.Color` to `uint64`, require `Scope.ResolveColor` on tokens, and unify `CurrentColor` and `ParseColor`. (#5162, #5164, #5242 by @oneo-me)
- Remove `DeferredColor`, `DeferredColors`, `DeferredEdgeColors`, `ColorValue`, `ParseColorValue`, and `PaintDeferred`. (#5242 by @oneo-me)
- Remove `Style.Box`, `ui.HStack`, `ui.Spacer`, `ui.Text*`, `ui.Tabular`, `ui.Icon*`, and `ui.Colored`/`Filled`/`Fixed`. (#5162, #5164, #5242 by @oneo-me)
- Drop `*core.Scope` from `ui.FocusRing` and `ui.Hovered`, and make `ui.CardStyle` a `core.Style` value. (#5242 by @oneo-me)
- Pass `core.PressEvent` with held modifier keys to `ui.Link.OnPress`. (#4932)
- Replace `core.View.WheelNotchesOnly` with `core.View.WheelActivation` and return `bool` from `core.View.OnWheel`.
- Show a view's own style during keyframe `Delay` and after the final iteration on every backend by default. (#5377 by @houko)
- Report the active keyboard layout's own letter in `KeyEvent.Key` on Windows and the web too, such as Cyrillic. (#5867 by @oneo-me)
- Count `base.Carousel` slides in tree order when the track runs right to left, matching `Index` and `OnChange`. (#5356 by @oneo-me)
- Replace `AccessibilityDocument.SelectionBounds` with `Runs`, placing text on the `core.Text` showing it. (#4813)
- Take only an expression in `core.Ref.Evaluate`, wrapping statement blocks as `(() => { ... })()`. (#5694 by @houko)
- Editor: Offer Escape to a `richeditor` plugin only when `TakesEscape` is true, and return `Search` as an `Extension`. (#4857, #6196 by @oneo-me, @carvalab)
- Editor: Pass `ScrollAlignment` and `animate` to `richeditor.Ref.RevealPosition`, and a break side to `CoordsAtPos`. (#5639, #5640, #5641 by @oneo-me)
- Editor: Remove `CaptureKeys`, `LastKey`, and `KeyCount` from rich-editor suggestions in favor of `OnKey`. (#5639, #5641 by @oneo-me)
- GPU: Keep `NewHardwareRenderer` for drawing, move Vulkan compute to `NewComputeRenderer`, and own `WriteTexture` bytes. (#4870, #5487 by @oneo-me)
- CLI: Leave non-store macOS packages unsigned without `-sign` or `sign.identity` (pass `-sign -` for ad hoc). (#5669, #5670 by @oneo-me)
- nsgotest: Embed `PointerState` on `Event`, use `[]HeaderSymbol` on `ScreenConfig`, and use `DrawingRenderer`. (#5028, #5385, #5446, #5447 by @oneo-me)
- nsgotest: Remove `App.ScrollHandle` and require `PopupMaterials` explicitly for material popups on macOS. (#5207)
- GPU: Refuse WGSL operators that need parentheses, such as `a && b || c`, as browsers do. (#6799, #6802 by @oneo-me)
- GPU: Report copies between textures of different sample counts, or past their bounds, instead of clipping them. (#6699 by @oneo-me)
- CLI: Reject `apple.info` keys NSGo writes itself, naming the setting to use instead. (#6394 by @oneo-me)
- nsgotest: Limit `NoGPUCompute` to what WebGL 2 and GLES 3.0 share, with `EditGPUFeatures` to turn features on. (#5340 by @oneo-me)

### Added

- Core: Add `NewLinkedSignal`, `Scope.Carry`, `FocusOnTyping`, `WatchBounds`, `WatchDirection`, and `AppDirs`. (#4865, #5182, #5211, #5220, #5356, #5515, #6252, #6476 by @oneo-me, @houko)
- Core: Add stylus `PointerState`, `View.OnAuxClick`, `TouchPassive`, `CancelPress`, and YAML action keymaps. (#5028, #5032, #5144, #5265, #5766 by @oneo-me)
- Core: Add `AccessOpen` confining, `ClipboardOptions.HTML`/`Done`, `SaveOptions` filters, and `Scope.PickMedia`. (#5082, #5168, #5639, #6386, #6387, #6398, #6411 by @oneo-me, @houko, @rxliuli)
- Core: Add `Native.Focusable`, `Input` context-menu actions and reactive `Func` props, and `Ref.CommitComposition`. (#4934, #5072, #5204, #5308, #5309, #5311 by @oneo-me)
- Core: Add `FadingEdge`, `ScrollbarInset`, `FlexContent`, and `List` `RevealIndex`, `OnPrefetch`, and `RetainNearbyRows`. (#5034, #5043, #5403, #5958 by @oneo-me, @houko, @XiaoMengXinX)
- Core: Add `RoleList`, `RoleListItem`, `RoleTabPanel`, `RoleTimer`, `AccessibilityCurrent`, and `ElementsHidden`. (#5113, #5165, #5383, #5408, #6300 by @houko)
- Core: Add `Drawing.SetDither`, `Path.Grow`/`Reset`, `NewDrawing`, `KeyframeAnimation.Fill`, and `LayoutAnimation.OnEnd`. (#5377, #5384, #5405, #5492, #5522, #5733, #6490 by @oneo-me, @houko)
- Styles: Add `@container` queries, `BackgroundClip`, `DecorationZigzag`, `TextIndent`, `ClipPath`, and `FontSmoothing`. (#5044, #5074, #5112, #5140, #5333, #5426 by @oneo-me, @Laotree, @henry-wm)
- Styles: Support theme tokens and `calc()`/`min()`/`max()`/`clamp()` in classes, `cubic-bezier`, and `transition-[...]`. (#5198, #5199, #5201, #5331 by @oneo-me, @QuentinHsu)
- Desktop: Add `desktop.SetAppIcon`, `PanelOptions.Floating`, `WindowLevelScreenSaver`, and Linux primary selection. (#4900, #4984, #5084, #5158)
- Mobile: Add iOS `HoldBackgroundTime`, `OnFileDrop`, `UITextLoupeSession`, `HeaderSymbol.Badge`, and header scroll fade. (#5169, #5446, #5762, #5877, #6296 by @oneo-me, @rxliuli)
- Mobile: Add Android fast-follow asset packs, `allow_backup`, `min_sdk`, `screen_orientation`, and `SharedItem.Subject`. (#5002, #5003, #5106, #5345, #5762 by @oneo-me)
- Media: Add `CanPlayMedia`, `MediaDecoders`, `screencapture.PickStream` audio, Linux MPRIS 2, and web Media Session. (#5527, #5528 by @oneo-me, @Moraxyc)
- Media: Add `audio.MonoOutput`, `PlayerOptions.LoopEnd`, and `Voice` `Offset`, `LoopStart`/`LoopEnd`, and `FadeIn`. (#5222, #5234, #5249, #5374, #5376, #5516, #5913 by @houko, @Laotree)
- Components: Add `MenuButton`, `Sheet` `Detents`/`Grabber`, `AlertConfig.Input`, `Dialog.Busy`, and `NoCloseOnEscape`. (#5005, #5012, #5067, #5069, #5393, #5969, #6032 by @oneo-me, @houko)
- Components: Add `DataTable` cell range selection/copy, `dock.Area.OnPanelDropOutside`, and divider double-click reset. (#4866, #5007, #5008, #5211 by @oneo-me)
- Components: Add `Composer` `ContinueLists`/`SubmitBehavior`/`EditorHeight`, `NumberInput.Live`, and alphanumeric OTP. (#5112, #5996, #6003, #6159, #6268, #6455 by @houko, @Laotree)
- Components: Add `Select` controlled search, `Combobox` `AutoFocus`/`NoFilter`/`Loading`, `OnDraftChange`, and `Row`. (#5067, #5207, #5970, #6144 by @oneo-me, @houko)
- Editor: Add snippet completions, SQL highlighting, `ToggleTabMovesFocus`, and `ReadOnlyFunc`/`SoftWrapFunc`. (#5053, #5213, #5950, #6246, #6270, #6402, #6417 by @houko, @iceyy-y)
- Editor: Add `DiffView` `Decorations`, `NoHighlighting`, `StatsOf`, and `IgnoreWhitespace`, and `TextView.Headings`. (#5209, #5400, #5401, #6309, #6471 by @oneo-me, @houko)
- RichEditor: Auto-grow up to `MaxHeight`, track scrolling, preserve link titles, and add regex escapes and `$&`/`$$`. (#4857, #5638, #5640 by @oneo-me, @carvalab)
- Terminal: Add Sixel and iTerm2 inline images, bundled themes, `MouseReportingBypass`, `SelectedText`, and TUI cells. (#4985, #5171, #5219, #5415, #6262, #6320 by @oneo-me)
- GPU: Add 3D and mip/layer storage textures, `@builtin(frag_depth)`, float/`RG11B10Float`, and `CheckPipelineLowering`. (#5097, #5317, #5339, #6023, #6027, #6050 by @houko)
- GPU: Add handle `Closed`/`OnClose` hooks, `SurfaceSampleCount`, `ViewDimension` checks, and indirect/step-rate flags. (#5259, #5334, #5461, #5908, #6258, #6259 by @houko)
- WebView: Add `AllowNavigation`, `OnDownloadStart`, `OnFullScreenChange`, `Inspectable`, and `RunInBackground`. (#5108, #5351, #5518, #5696, #5701, #5703, #6460 by @oneo-me, @houko)
- i18n: Add pure-Go CLDR `NewCollator`, `FormatUnit`, `FormatRelativeTime`, `FormatList`, and `FormatNumberWith` options. (#5193, #5194 by @oneo-me)
- Services: Add experimental Linux BlueZ (`ble`), Linux Secret portal, `gamepad.WithBackButtons`, and widget animations. (#5154, #5381, #5394, #5964 by @operaodev, @v-elves, @houko)
- Targets: Add HarmonyOS stylus/accent/transition/`ClipPath`, web `onPanic`/`onExit` and `web.mount`, and `build.cgo`. (#5079, #5087, #5132, #5193, #5221, #5316 by @oneo-me, @houko)
- CLI & Testing: Add `nsgo check -format json` and Tailwind checks, `-embed -slices`, and `LayoutTree`/`ViewPacing`. (#5165, #5433, #5903, #5915, #6110, #6462, #6543 by @houko, @iFwu)
- Core: Add `Window.Focused`, `Env.WindowFocused`, `DirectoryFromURL`, and `ClipboardOptions.Done` on more targets. (#5089, #6395, #6552, #6586 by @houko, @oneo-me)
- Core: Honor `KeyframeAnimation.FrameRate` natively and report `View.AccessibilityCurrent` on every target. (#5167, #5525, #6598, #6626 by @oneo-me)
- Desktop: Add app shortcuts to Dock menus, Jump Lists, and Linux launchers, and `WindowControls.Offset`. (#5086, #5544, #6594, #6628 by @oneo-me)
- Desktop: Blend Windows and Linux menu bars with the title bar, enable Edit items by the focused editor, and add Linux F11. (#5086, #5656, #6594, #6636 by @oneo-me)
- Linux: Blur behind popups through the compositor and authenticate users with polkit's dialog. (#5291, #6469, #6614 by @oneo-me, @houko)
- Mobile: Add `apple.devices`, hardware Tab and F1–F24 from a focused `Input`, and Android's file picker for web pages. (#5287, #5712, #6394, #6641 by @oneo-me)
- Mobile: Report a page's element full screen on Android through `WebView.OnFullScreenChange`. (#5707 by @oneo-me)
- Mobile: Tell iOS, tvOS, and Android hosts once when an embedded app has stopped. (#6657 by @houko)
- Components: Add reactive `*Func` twins across `base` and `ui`, and pull to refresh on `List` with `OnRefresh`. (#5749, #6516, #6635 by @oneo-me, @houko)
- Components: Add `ResizeHandleState` styling to `dock.Area` and `ResizablePanelGroup`. (#5628, #6631 by @everyx, @oneo-me)
- Components: Show `PopupMenu` and `MenuButton` menus on the web, and `TextView`'s link menu on iOS and the web. (#5292 by @oneo-me)
- Editor: Draw inline IME preedit text, clause underlines, and carets inside a composition. (#5607, #6627 by @oneo-me)
- GPU & Terminal: Support `FormatBGRA8UnormSRGB` on WebGL 2 and Kitty graphics feature queries. (#5325, #5592, #6632 by @oneo-me)
- Services: Add `systemproxy.ForRequest` and let `updater/component` fetch another app's signed installer. (#6468, #6533 by @houko)
- Targets: Add `harmonyos.orientation`/`min_sdk` and `web.brotli_quality`, and draw zigzag decorations on more targets. (#5347, #5431, #6624, #6629, #6650 by @oneo-me, @houko)
- nsgotest: Record haptics in `App.Haptics` and show the crashed thread of a simulator app that ends in a test. (#6741, #6753 by @houko, @oneo-me)
- nsgotest: Add `App.SetPickError`, `NSGO_TEST_TIMEOUT_SCALE`, and `nsgo test -target web -server`. (#5464, #5635, #6760, #6893, #6926 by @houko, @oneo-me)
- Editor: Add `OnLinePress` to `DiffView` for presses on a line's text by pointer, keyboard, or screen reader. (#5530)
- GPU: Add `NewSoftwareRendererFromConfig`, and hardware and compute renderers that can run on software adapters. (#5360, #5535 by @oneo-me)
- GPU: Add BC4, BC5, EAC R11/RG11, 16-bit unorm, and one- and two-channel half-float textures. (#5460, #5534)
- Android: Take files dragged in from other apps with `OnFileDrop`, and magnify text as selection handles move. (#5512, #6307 by @oneo-me)
- Components: Add a one-row look, `Variant: chat.ComposerInline`, and `MaxLines` to `chat.Composer`. (#6095 by @oneo-me)
- Accessibility: Tell screen readers a control's keys with `View.KeyShortcuts` and the `Shortcut` of `ui` controls. (#5828 by @oneo-me)
- Terminal: Add `Ref.Viewport` and `View.OnViewportChange` to align content with a terminal's rows. (#6284 by @oneo-me)
- Linux: Open a menu bar's menu with Alt and the first letter of its title. (#5953 by @oneo-me)
- Media: Read bundled files in parts with `Scope.OpenAsset`, a seekable reader for long media. (#5538 by @oneo-me)

### Changed

- Core: Cut view commit, text cache, Tailwind class merge, frame-move, and layout stats overhead, and add phase traces. (#5520, #5521, #6476 by @oneo-me)
- Core: Preserve native views and focused inputs across `Dynamic` reruns, append `storage.log`, and narrow `List` culling. (#4888, #4917, #4960, #5182, #5185, #5343, #5403 by @oneo-me, @XiaoMengXinX)
- Core: Keep renamed or moved public APIs for one minor release as deprecated `//go:fix inline` forwarders. (#4899)
- Components: Eliminate quadratic passes in large `RichEditor`, `Editor`, `TextView`, `Combobox`, `DiffView`, and `Plot`. (#5230, #5503, #5504 by @oneo-me)
- Media & Canvas: Support 12032×9024 bitmaps, zero-alloc `FillRect`/`StrokeRect`, shared rasters, and Java decodes. (#4883, #4896, #5047, #5825, #6006 by @oneo-me, @Moraxyc, @houko, @Laotree)
- Rendering: Unify border-over-child stacking, 8-space `Text` tabs, `SelectionColor` tinting, and stack transitions. (#5141, #5178, #5892, #5893, #5896, #6311 by @oneo-me)
- Apple: Keep iOS navigation bars fixed across pushes, morph iOS 26 Liquid Glass `MenuButton`s, and decode in sRGB/P3. (#4872, #5069, #5617, #5769, #5972 by @oneo-me)
- Android: Widen `TEXT_BATCH` stack packing, cut blur/frame/bitmap allocations, and use native system scroll indicators. (#4910, #4961, #4962, #5035, #5522, #6476 by @oneo-me, @XiaoMengXinX)
- Linux & Windows: Cut view memory ~45%, widen Linux text batches, nine-slice D2D shadows, and draw Win11 materials. (#4871, #4873, #5207, #5444, #5501, #6013, #6476 by @oneo-me)
- CLI: Narrow cross-target `nsgo check`, emit one-line `nsgo i18n` catalogs, and parallelize `nsgo test -target web`. (#5105, #5160, #5304, #5669, #6264 by @oneo-me, @OpenWaygate)
- Core: Reduce CPU time and allocations in commits, reactive updates, list sync, Tailwind, colors, and i18n. (#6532 by @houko)
- Components: Speed up streaming Markdown, search, editors, data tables, plots, flows, commit graphs, and large diffs. (#6512 by @houko)
- Terminal & GPU: Reuse `Mirror` render state, and speed up shader parsing and the software GPU device. (#5821, #5822, #6658 by @houko, @oneo-me)
- Android & Linux: Share a backdrop capture among nearby effects, and take no Android frames for hidden animations. (#5411 by @oneo-me)
- Rendering: Slide and cross-fade popped stack pages out over the page below outside iOS. (#5143, #6582 by @oneo-me)
- Web: Leave the WOFF decoder out of releases that never use it. (#6652 by @houko)
- Rendering: Reduce allocations in interaction looks, tooltip target scans, and streaming text fades. (#6805 by @houko)
- Web: Draw `DrawVertices` quads as native images, and raster only the visible part of a mesh. (#5829 by @oneo-me)
- Terminal: Scroll by pixels with touchpads, touch, and the scroll bar, which may rest between two rows. (#6563 by @oneo-me)
- Android: Package sound and video resources uncompressed in APKs, so players read them in place. (#5538 by @oneo-me)

### Deprecated

- GPU: Deprecate the `NewSoftwareRendererWith…` functions in favor of `NewSoftwareRendererFromConfig`. (#5535 by @oneo-me)

### Fixed

- Core: Fix `List` anchor/reorder drift, nested mounts, lazy `Each` reveal reflows, and spare-cell animation suspension. (#4881, #4958, #5468, #5469, #5483, #5956, #6111, #6221 by @oneo-me, @houko, @XiaoMengXinX, @rxliuli, @Laotree, @iFwu)
- Core: Fix responder bubbling, double-click modal dismissal, `Dynamic` hover/holder handoff, Tab order, and `OnError`. (#5387, #5836, #6108, #6359, #6376, #6486, #6492, #6530 by @oneo-me, @houko, @XiaoMengXinX, @J4ck1e2000, @iFwu)
- Layout & Styles: Fix intrinsic flex `MinWidth`, wrapping `MaxContent`, `AspectRatio` clamping, and `Fixed` insets. (#4941, #5201, #5391, #5392, #5957, #6031, #6335, #6405 by @oneo-me, @houko, @J4ck1e2000, @iceyy-y, @kvnloo, @751836594)
- Layout & Styles: Eliminate arm64 fused multiply-add color, gradient, raster, and keyframe drift relative to amd64. (#5297, #5914, #6021, #6079, #6163 by @houko)
- Accessibility & Input: Fix modal screen-reader isolation, non-Latin shortcuts, Tab stops, Escape, and read-only Return. (#5115, #5204, #5358, #5774, #5867, #5868, #5869, #5871, #6196, #6202, #6357, #6362 by @oneo-me, @houko)
- Components: Fix `DataTable` RTL, cell Tab stops, and column sizing, `DatePicker` presets, and `DockArea` compact drags. (#5211, #5341, #5398, #5862, #5998, #6010, #6160, #6244 by @oneo-me, @houko, @Laotree, @J4ck1e2000)
- Components: Fix `Slider`/`Carousel` RTL, popup focus restoration, disabled field fading, and `Dialog` tall scrolling. (#5207, #5356, #5626, #5627, #5761, #5771, #5881, #5949, #5958, #6011, #6064, #6242, #6243, #6361 by @oneo-me, @houko, @J4ck1e2000, @everyx)
- Editor: Fix CJK carets, 20k-line horizontal scrolling, `ReplaceAll` >10k matches, echo races, and iOS touch selection. (#5227, #5348, #5400, #5951, #6160, #6246, #6275, #6280, #6329 by @oneo-me, @houko, @rxliuli)
- RichEditor: Fix Select All commands, IME composition undo/replacement, RTL tables, bubble menus, and Markdown saves. (#4890, #5217, #5362, #5363, #5365, #5638, #5639, #5640, #5810, #5820, #6107, #6118 by @oneo-me, @J4ck1e2000, @iFwu, @751836594)
- TextView & Terminal: Fix CJK autolinks, padded-span selections, table floors, Sixel/Kitty seams, and TUI layout. (#4945, #4985, #5171, #5215, #5225, #5230, #5248, #5415, #6358, #6421 by @oneo-me, @houko, @everyx, @Diffumist)
- GPU: Prune non-fragment WGSL helpers, and fix WGSL handle helpers, built-in stages, AMD `insertBits`, and `select`. (#4891, #5335, #5532, #5629, #5650, #5651, #5912, #6049, #6053, #6066, #6151, #6476 by @oneo-me, @houko, @J4ck1e2000, @751836594)
- GPU: Fix D3D11 graphics storage, Metal discrete buffers, GL OOMs and upright textures, and software taps. (#5247, #5324, #5338, #5339, #5419, #5488, #5489, #5624, #5675, #5708, #5722, #6156 by @oneo-me, @houko, @Laotree)
- GPU: Fix frame fences, handle races, image texture conversions, draw index bases, and WebGL buffer copies. (#5986, #6015, #6017, #6020, #6045, #6214, #6258, #6260, #6292 by @houko, @J4ck1e2000)
- Media: Trim MP3 delays, fix WebP colors and VP8X sizes, and share frozen canvas pixel buffers. (#4875, #4926, #4939, #5024, #5110, #5276, #5647, #5906, #6042, #6059, #6147, #6148, #6314, #6348 by @oneo-me, @houko, @J4ck1e2000, @abdelrahmanwesamgad, @AtharvVhanalkar, @751836594)
- WebView: Support CSP-strict `Evaluate`, dialog/file prompts, pointer lock, hidden reloads, and Android `WebHTML` bridge. (#5694, #5695, #5697, #5698, #5699, #6476, #6477 by @oneo-me, @houko)
- Apple: Fix autorelease pools, CJK selection/breaks, synthetic italics, gradients, and full-screen hide. (#4980, #4999, #5264, #5272, #5332, #5364, #5389, #5423, #5471, #5486, #5498, #5531, #5622, #5646, #5891, #5894, #5905, #6456 by @oneo-me, @houko, @J4ck1e2000, @iFwu, @Laotree)
- Apple: Fix macOS 27 titlebars/trays/privacy, sub-image renders, input baselines, file drags, and trackpad swipes. (#5336, #5648, #5769, #5952, #5976, #6070, #6094, #6353, #6455, #6475 by @oneo-me, @houko, @J4ck1e2000, @rxliuli, @ayangweb, @abdelrahmanwesamgad, @monkeyWie)
- Apple: Fix iOS 26 header glass, expanded `SplitView` hangs, view filters, first-use `gpu.View`/haptics, and sheets. (#5301, #5446, #5688, #5972, #6106, #6130, #6133, #6154, #6155, #6287, #6390 by @oneo-me, @houko, @rxliuli)
- Android: Fix scroll/clip gates, pull-to-refresh, zoom/snap settling, and touchpad wheel/pinch. (#4878, #4885, #4909, #4946, #4947, #4956, #4957, #4983, #5102, #5245, #5671, #5884, #6124, #6198, #6199, #6339, #6347, #6450 by @oneo-me, @houko, @XiaoMengXinX, @J4ck1e2000, @XYenon)
- Android: Fix input selection/undo, modal keyboard focus, CJK text retries, picked-image OOMs, and 3D transitions. (#5021, #5457, #5482, #5672, #5762, #5778, #5859, #5896, #6025, #6026, #6311 by @oneo-me, @houko, @XiaoMengXinX)
- Linux: Fix Wayland activation and backdrop blur, GTK 4.14 glyph widths, Pango CJK baselines, and BlueZ cancel. (#764, #4913, #4929, #4994, #5229, #5310, #5451, #5490, #5491, #5584, #5718, #5850, #5990, #6029, #6067, #6470 by @oneo-me, @houko, @everyx, @operaodev)
- Linux: Fix IBus composition, input paste/focus events, popup placement, window sizing, alerts, and tray restarts. (#5772, #5773, #5848, #5849, #5853, #5857, #5861, #5863, #5865, #5866, #5872, #5875, #5878, #6013, #6037, #6363, #6385 by @oneo-me, @houko)
- Windows: Fix IME `FocusOnTyping`, ARM64 emoji/UIA, input scaling/drops, clipboard, and dark resize. (#4862, #4907, #4995, #5063, #5509, #5618, #5734, #5782, #5858, #5870, #5873, #5874, #5876, #6197, #6316, #6317, #6369, #6476 by @oneo-me, @houko, @Moraxyc, @iceyy-y, @NemoAlex)
- Windows: Fix nine-sliced D2D swap-chain retries, tray menus, MSIX/path validation, and busy-file reinstalls/uninstalls. (#5240, #5412, #5444, #6022, #6080, #6164 by @oneo-me, @houko, @ayangweb)
- Web: Fix Chromium image freeing, touch/scroll/hit-slop/IME handling, and tinted image caching. (#5223, #5273, #5372, #5388, #5439, #5764, #5765, #5766, #5767, #5880, #5882, #6182, #6298, #6334, #6337, #6422 by @oneo-me, @houko)
- Web: Fix modal stacking and entrance cancellation, accessible groups, and keyframe continuity. (#5407, #5768, #5854, #5855, #5856 by @oneo-me, @houko)
- HarmonyOS & MiniProgram: Fix ArkUI hit-testing, sticky headers, and scroll zoom, and mini-program/game touches. (#5883, #5898, #5899, #5900, #5901 by @oneo-me)
- Updater & CLI: Fix cross-process update locks, in-place macOS bundle swaps, icon fallback without Xcode, and CI runners. (#4856, #4940, #5118, #5189, #5367, #5463, #5704, #5961, #5993, #5994, #6019, #6454 by @oneo-me, @houko, @Laotree, @carvalab, @henry-wm, @751836594)
- nsgotest: Isolate target file/URL actions, fix simulator logs and header presses, and align headless focus waits. (#4959, #4979, #5165, #5379, #5380, #5382, #5608, #5692, #5916, #5919, #5947, #5968, #5974, #5991, #5995, #6038, #6047, #6063 by @houko, @J4ck1e2000)
- nsgotest: Fix macOS popup screenshots, iOS/Android scroll steps, posted dialog presses, and offscreen audio/idle tests. (#6073, #6077, #6129, #6132, #6140, #6174, #6222, #6223, #6253, #6282, #6295, #6364, #6374, #6457 by @oneo-me, @houko)
- Core: Fix overlay and grid item widths, wrapping columns with `MaxHeight`, and lists that lose their focused row. (#6580, #6752, #6769, #6771 by @houko)
- Core: Fix `PanEvent.Position` in nested views and through transforms, and tooltips that stop updating. (#5674, #6768 by @oneo-me, @houko)
- Accessibility: Keep Tab and screen readers in tree order under `ZIndex` and recycled `List` rows. (#5277, #5278, #5279, #6602, #6617, #6620 by @oneo-me)
- Accessibility: Fix hidden canvas announcements, `DataTable` under VoiceOver, command palette rows, and Windows alerts. (#5519, #6487, #6623, #6873 by @oneo-me, @houko)
- Input: Fix `insert`, `printscreen`, and `f13`–`f20` keys, and Android's `LongPress` taking twice its time. (#6685 by @oneo-me)
- Components: Keep the fill of disabled checked controls and list and line numbers on one line, and wrap long first words. (#6426, #6428, #6750 by @houko, @oneo-me)
- Terminal: Open links with a tap on touch screens, and show Kitty images placed relative to a placeholder. (#5591, #6748 by @oneo-me)
- GPU: Copy every layer, slice, and block-compressed or depth texture, and keep BGRA colors in place on every backend. (#5325, #6699 by @oneo-me)
- GPU: Render to mip levels, layers, and 3D slices on more backends, and keep 4x views antialiased. (#5285, #5323, #6722, #6723 by @oneo-me)
- GPU: Fix WGSL side-effect order, helper barriers, vertex atomics, `PreciseMath` NaN, and Windows offscreen images. (#5453, #6579, #6687, #6715, #6726, #6778, #6784, #6792 by @oneo-me)
- Canvas: Keep geometric-precision text smooth beside emoji and joiners, and fade emoji with their letters. (#6230, #6639, #6649, #6678, #6683, #6684, #6691, #6698 by @oneo-me)
- Media: Keep Linux apps responsive when audio outputs or the sound server hang, and loops playing as outputs change. (#6502, #6808, #6809, #6811, #6819 by @oneo-me, @houko)
- Media: Keep Android loop points to the microsecond, and web and mini-game sounds evenly on time. (#5539, #6706, #6714 by @oneo-me)
- WebView: Lay out pages that load while hidden, and keep Android apps running without a WebView provider. (#5116, #5731, #6548 by @oneo-me, @houko)
- iOS: Keep a three-column `SplitView` from ending the app on iPad, and match its sliding columns' corners. (#6105, #6642, #6741 by @oneo-me)
- iOS: Fix nested scroll drags, sheets opened while another closes, keyboard insets and looks, and bar presses. (#5466, #5470, #5634, #6615, #6622, #6749, #6751 by @rxliuli, @oneo-me, @houko)
- Apple: Fix centered emoji on macOS 26, new windows covering the front one, and a hanging notification service. (#6397, #6494, #6525 by @houko)
- Apple: Let hosts release an embedded view in its `onError`. (#6657 by @houko)
- Android: Fix keyboard hand-off between pages, embedded safe areas, picked CSV files, and `Font.Language` in canvases. (#5496, #6553, #6609, #6610, #6611 by @houko, @oneo-me)
- Android: Leave a page's full screen by Escape or as its view hides, and restore the user's per-app language. (#5667, #5707 by @oneo-me)
- Linux: Fix clipped, indented, letter-spaced, and long-word text, placeholders, and long values in inputs. (#5137, #5939, #6427, #6575, #6717, #6718 by @oneo-me, @houko)
- Linux: Fix menu freezes and focus on GTK 4.14, window heights, clipped shadows, and quitting with nested GPU views. (#5206, #6472, #6558, #6592, #6636, #6664, #6720, #6736 by @oneo-me, @houko)
- Windows: Compose from the first letter, also in embedded views, and fix input menus and clicks by aligned text. (#5063, #6593, #6728, #6737, #6791 by @NemoAlex, @oneo-me)
- Windows & Linux: Select transformed text under the pointer, and run key bindings from Edit menu roles. (#5484, #5941, #6636 by @oneo-me)
- Web: Fix builds without Liquid Glass, pans on page blur, and clipped glass backdrops. (#5744, #6638, #6679 by @oneo-me, @houko)
- HarmonyOS & MiniProgram: Fix hit-testing of moving layers, font families, Han forms, and placeholders. (#5300, #5497, #5572, #6601, #6633 by @oneo-me)
- nsgotest: Fix `-offscreen` macOS runs, undo steps, second-window menus, and Return in multiline fields. (#5467, #6396, #6595, #6599, #6612, #6616, #6767 by @houko, @rxliuli, @oneo-me)
- nsgotest: Reach far views, pass over untouchable ones, end transitions between steps, and release finished subtests. (#5173, #5174, #6491, #6806, #6818, #6838, #6853, #6868 by @oneo-me, @houko)
- CLI: Show panics of Examples and `TestMain` in `nsgo test`, and align its web key and composition steps. (#6568, #6676 by @houko, @oneo-me)
- Apple: Fix macOS selection of transformed text, its scrolling while dragging, and multiline placeholders. (#6834, #6862, #6921 by @oneo-me)
- Android: Keep translucent text colors, and pack apps without NSGo's runtime with their activity aliases. (#6186, #6906, #6940 by @oneo-me)
- iOS: Let VoiceOver reach the options of a select, combobox, or date picker shown as a sheet. (#6882 by @houko)
- Linux: Play to the output `audio.SetOutputDevice` chooses, and launch AppImages with `DBusActivatable` set. (#5524, #6844, #6905 by @oneo-me)
- Linux: Launch Flatpaks from menus and through D-Bus activation, and install those with URL schemes or file types. (#6916, #6927 by @oneo-me)
- Web: Let a mouse drag select the selectable text of a pressable view. (#5530)
- Windows & Linux: Size growing multiline inputs to their lines, and on Windows follow `LineHeight` and stay fast. (#5943, #6810, #6856 by @oneo-me)
- Media: Keep apps on Apple and Windows responsive when an audio output does not answer. (#6843 by @oneo-me)
- GPU & Media: Load `file:` URLs with a drive or share on the software GPU, and refuse those naming another host. (#6879 by @oneo-me)
- GPU: Refuse formats and indirect draws on the software GPU that its features rule out. (#5340 by @oneo-me)
- macOS & Linux: Enable a context menu's editing and window items by the window it opened in, not the key window. (#6936, #6950, #6994 by @oneo-me)
- Windows: Keep translucent drag images' colors, and run the app menu's shortcuts in windows without a menu. (#6024, #6908 by @oneo-me)
- Web: Follow what other tabs write to an app's storage, in `localStorage` and IndexedDB. (#6291 by @oneo-me)
- nsgotest: Press a view at the end of a scroll view on Android, whose stretched edge took the press.
- Linux: Hide an auto-hiding menu bar once its menu closes, and keep focus as `NoActivate` panels show under sway. (#5621, #5953 by @oneo-me)
- Windows & Linux: Leave `YieldsToMenu` keys to the app menu's items in windows the app opened. (#6931 by @oneo-me)
- CLI: Build targets other than macOS with a notary key and no signing identity. (#6883, #6944 by @oneo-me)
- nsgotest: Follow a menu a second window sets in the headless macOS menu bar. (#6955 by @oneo-me)

### Security

- Re-verify mirror update manifests against the origin and adopt newer origin builds to prevent stale mirror pinning. (#4901 by @houko)
- Scope update manifest replay protection to the installation's own channels so other channels cannot mask replays. (#4901 by @houko)
- Reject update manifests naming a different application ID and emit the app ID from `nsgo build` and `nsgo sign updates`. (#4901 by @houko)
- Cap update downloads strictly at the signed byte length and fail sources that truncate payloads early. (#4901 by @houko)
- Restrict the macOS update helper to requests from the parent app and re-verify staged bundles before swapping. (#4901 by @houko)

### Migrating from 0.7

- `core.Color`: now `uint64` carrying semantic tokens, `CurrentColor`, and `ParseColor("color-mix(...)")`; remove `DeferredColors`, `ColorValue`, `ParseColorValue`, and `PaintDeferred`, and call `cx.ResolveColor(c)` before `.Components()` or `.Dark()`.
- `ui` stacks, text, icons, and fills: replace `Style.Box` / `ui.HStack` / `ui.Spacer` with `core.VStack` / `core.HStack` / `core.Spacer`, `ui.Text*` with `core.Text` (`core.Format`), `ui.Icon*` with `core.Icon`, and `ui.Colored`/`Filled` with `core.Color*`/`ui.Color*`.
- `ui` style helpers: `ui.FocusRing(cx)` → `ui.FocusRing()`, `ui.Hovered(cx, c)` → `ui.Hovered(c)`, `ui.CardStyle(cx)` → `ui.CardStyle`.
- `ui.Link.OnPress`: `func()` → `func(core.PressEvent)`.
- `core.View` wheel handling: `WheelNotchesOnly: true` → `WheelActivation: core.WheelActivation{Source: core.WheelNotches}`; `OnWheel: func(e core.WheelEvent)` → `OnWheel: func(e core.WheelEvent) bool`.
- `core.KeyframeAnimation`: set `Fill: core.AnimationFillForwards` (or `Both`) to retain the final keyframe after completion.
- `core.Ref.Evaluate`: pass a single JS expression; wrap multi-statement scripts in `(() => { ... })()`.
- `core.AccessibilityDocument`: replace `SelectionBounds` with `Runs` (`[]core.AccessibilityRun`) on the rendered `core.Text`.
- `base/richeditor`: set `Plugin.TakesEscape`, add `richeditor.Search(...)` to `Extensions`, update `RevealPosition(pos, align, animate)` and `CoordsAtPos(pos, side)`, and replace suggestion `CaptureKeys`/`LastKey`/`KeyCount` with `OnKey`.
- `gpu`: use `gpu.NewComputeRenderer` for headless Vulkan compute/ray queries, and pass an unaliased slice to `Device.WriteTexture` (which takes ownership without copying).
- `gpu` copies: use `ResolveTexture` between textures of different sample counts, and keep copies within their texture or buffer.
- WGSL: add parentheses where operators mix, such as `(a && b) || c` or `a << (b + c)`.
- `nsgotest`: turn on what a test of `NoGPUCompute` needs beyond WebGL 2 and GLES 3.0 with `nsgotest.EditGPUFeatures`.
- `apple.info`: move keys NSGo writes itself to the setting the error names, such as `apple.devices`.
- `nsgo build` on macOS: pass `-sign -` explicitly for ad-hoc signing when no signing identity is configured.
- `nsgotest`: read `ev.Pointer` from `PointerState`, use `[]HeaderSymbol` on `RightSymbols`, use `nsgotest.DrawingRenderer` instead of `RenderDrawing`, drop `ScrollHandle`, and set `Env{PopupMaterials: true}` for material popups.

```diff
// Unified semantic and deferred colors on core.Style
- mix, err := core.ParseColorValue("color-mix(in srgb, currentColor 50%, white)")
- s := core.Style{
-     DeferredColors: &core.DeferredColors{Background: core.CurrentColor},
-     Shadows:        []core.BoxShadow{{Spread: 2, DeferredColor: mix}},
- }
+ mix, err := core.ParseColor("color-mix(in srgb, currentColor 50%, white)")
+ s := core.Style{
+     Background: core.CurrentColor,
+     Shadows:    []core.BoxShadow{{Spread: 2, Color: mix}},
+ }
```

```diff
// Core stacks, text formatting, and wheel consumption
- ui.HStack("gap-2", ui.Textf("Count: %d", n), ui.Spacer())
+ core.HStack("gap-2", core.Text{ContentFunc: core.Format("Count: %d", n)}, core.Spacer{})

- core.View{WheelNotchesOnly: true, OnWheel: func(e core.WheelEvent) { handle(e) }}
+ core.View{
+     WheelActivation: core.WheelActivation{Source: core.WheelNotches},
+     OnWheel:         func(e core.WheelEvent) bool { return handle(e) },
+ }
```
