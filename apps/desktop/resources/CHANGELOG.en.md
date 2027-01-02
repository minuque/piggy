# Changelog

## 0.6.5

### Added

- Workspace commit history loads in pages; the compare base menu is searchable
- Website redesigned in Dusk style with an interactive tour of five scenes
- Website download section adds macOS and Linux with one Terminal install bar

### Improved

- Traffic lights, sidebar buttons and session titles share one center line on macOS
- English UI uses abbreviated months and no longer pluralizes single background tasks
- Website scene screenshots follow the UI language and add an inbox sidebar scene
- Folding a project keeps forked child sessions and fixes dangling tree lines and counts; durations share one format that keeps minutes; codemode status sits on the right and the sidebar shows subagent model icons

## 0.6.4

### Added

- First macOS release, for Apple silicon and Intel, on macOS 13 or later; the app isn't notarized by Apple yet, so installing with the Terminal command on the website is recommended
- OpenCode Go joins the model list in onboarding

### Improved

- Onboarding shows model options in a single grid, animates height changes and no longer jumps at the top
- Fullscreen tables have resizable columns and match the alignment, padding and header style of tables in the session
- The pointer can move into the hover card of a commit in the workspace
- Fixed the annotation popup disappearing with the chat column when the right panel is fullscreen; the annotation input now starts at three lines and keeps its background
- Fixed spinners jumping back to the start when the view refreshes; refresh icons start and stop with loading
- Fixed leftover connector lines in the sidebar after child sessions are removed
- Fixed occasional state corruption while loading generated images
- Inputs turn red when validation fails
- Removed the preview from Appearance settings; the settings gear in the project menu shows only on hover

## 0.6.3

### Added

- The main area now keeps the conversation on the left with an exclusive panel on the right; terminal, browser, board, files and side chat all live there, and panel open, type and fullscreen state follow each session
- Side chat panel and a message-level side-chat entry: start a new thread with the same context; archive it when done, and deleting the parent session removes its side chats
- Chat without a project: the new Chats group can be pinned and sits after all projects; the sidebar can filter project-less sessions
- Multi-type file and diff preview, image and chart lightbox with native annotations: zoom and annotate images, comment inline on Git diffs, and quote selected file regions into chat
- Drag content from the right panel into the composer to quote it; quotes and attachments share one style
- Terminal tabs merge into the panel header, show program names with numbers and support right-click rename; the browser panel becomes two columns with a unified icon toolbar
- The board switches to native editing, screenshots and exports; the web Excalidraw editor and Mermaid-to-board are removed; browser and board screenshots support annotations
- Hover a table to copy it as Markdown, CSV or table format, or open it fullscreen; fullscreen tables fill the width, size height to content and keep the header fixed
- Tool rows show real tool names, and codemode expands its code and child calls; output cards show loading and empty placeholders
- The summary row shows what is running once a single step exceeds 3 seconds; messages show a waiting state immediately and tool summaries count up
- The turn summary card is now a single full-width frame and captures images produced by codemode
- GenUI gains an SVG component that checks layout before showing a drawing
- Play MCP-generated voice and video right in the session, with generated images tiled in proportion
- Settings rebuilt: grouped navigation with item-level search, scope moved beside the title, separate keycaps for shortcuts, and refreshed General and Appearance pages
- Models settings rebuilt: environment-variable keys, parameter subpages, fetch-model-list, and speed tests for disabled models
- The Core page becomes Runtime with autosaving text; project details split into General, Runtime and Instructions, and Add Project moves to the first row of the project dialog
- Extensions, skills and prompts redesigned: reloadable extensions, skill file switching and search targeting; built-in extensions share one group, keep inline command and tool lists, and use consistent English and Chinese names
- The Ask extension can be turned off; extensions, skills and prompts can be viewed and toggled by scope
- Notifications get a master switch and event-based grouping; a new Archive page manages archived sessions across projects with read-only preview
- All full-page empty states now use Hairline illustrations (14 figures)

### Improved

- Faster session switching, file tree and Git panel, plus smoother board zoom; expanded tool groups only create steps near the viewport and long replies lay out once
- Fixed missing fork, side-chat and terminal sub-items under pinned sessions; the pin icon cancels pinning on click and the new button uses a static icon
- Fixed the composer stealing focus while renaming and on home auto-focus
- Fixed right-panel open, type and fullscreen state leaking across sessions; panel transitions now slide symmetrically
- Fixed / command ordering: name matches come first and description matches are no longer listed
- Fixed the sidebar runtime timer widening the row, flickering subagent guide lines, and narrow-column empty-state and tree width issues
- Workspace layout now saves after dragging finishes and writes immediately; auto-collapse during drags uses the manual collapse animation
- Fixed settings save races and lost drafts: queued saves survive disconnects, drafts track sequence numbers, restored values are not written back, and only changed model parameters are submitted
- Fixed duplicate extension execution, prompt creation races, model-list rate limits and stale cached factories; overly long prompt names are rejected
- Fixed browser header background, collapsed file search, left-column scrollbar overlap, Pi update dialog size and off-center empty states
- Fixed image annotation drags not repainting, live text preview and async save blocking, and flickering generation placeholders and screenshot waits
- Fixed missing-glyph text drawing outside the canvas, pre-paint covering for browser and board, and light leaks on glass borders
- Fixed tool card argument display, bash command-line styling and success-only green checks on shell cards
- Fixed external session changes to return session_changed_elsewhere consistently; kept gateway error codes and removed the external-session fork entry
- Menus size to their longest item with no fixed minimum; danger items keep a light red background and text stop buttons turn danger-colored on hover
- Markdown code blocks now look like tool cards; message rows use 12px spacing and thinking and tool step durations share one style
- Usage stats are quieter and support inline refresh and per-provider quota refresh; model pricing is removed and unpriced models count as free
- Removed cross-session A2A collaboration, the Piggy scheduler and daily notes

## 0.6.2

### Added

- Reworked the task preview dialog: the title fits on one line, the task description comes first in the body and the model moves to the footer; opening it from the subagent panel or report row also shows the task description

### Improved

- Changelog, doc reader, file preview and user messages all follow the transcript typography settings
- Task descriptions and user messages share the same expand and collapse button
- Expanding and collapsing the background bar and archived list uses the collapse animation, and terminal exits sync right away
- Stopping from the background bar, task cards, preview dialog or sidebar asks for confirmation first
- Subagent guide lines in the sidebar no longer flicker; subagent rows support stop, archive, session tree, export and delete, and deleting returns to the parent session
- Subagent panel group headers align with row icons, with hover backgrounds spanning the full row
- The project context menu no longer repeats the project name
- Menus size to their longest item instead of a fixed minimum; menu hover uses the native highlight and danger items keep a light red background
- Text stop buttons turn danger-colored on hover

## 0.6.1

### Added

- Pick light and dark themes separately, with 8 built-in palettes each, from thumbnails in Settings → Appearance; the terminal, Mermaid diagrams and board background follow the theme
- Generative UI in the transcript: charts, tables and questions with their own interface, which you can fill in, skip or answer by typing
- Next message suggestions: after a reply, the empty composer offers a suggestion you fill in with Tab. On by default with one extra model call per turn; turn it off in the extension settings
- Drag to reorder queued messages; the edit, steer, interrupt-and-send and remove buttons are always visible
- Built-in extensions have interactive overviews, with detailed docs collapsed by default

### Improved

- New brand blue with higher contrast for text and links; buttons, dropdowns, search fields and keycaps share one style
- Reworked task and subagent preview dialogs, with consistent enter and exit motion across dialogs and popovers
- Sent messages now fade in in place
- Opening a session dismisses its notifications; session notifications stack and expand, and centered ones follow the main area
- Branch and context cards no longer cover the composer, and hovering the branch button shows the changes card again
- Fixed CPU and memory spikes caused by image caches evicting each other
- Fixed the sidebar expanding folders by mistake, sticky folder headers showing through and scrollbars covering content
- Fixed animation drift when first expanding extension commands and tools, and long button labels breaking the layout
- Fixed usage stats occasionally reading stale data

## 0.6.0

### Added

- Redesigned welcome home and first-run onboarding: a three-step pig peek flow, model picker over the full provider list, Kimi and MiniMax CN entries, with custom and more grouped apart
- Reworked composer: the model picker moves into the input card, new status bar, completion menu and attachment cards, and notifications, queued messages, questions and confirmations merge above the input card
- Redesigned transcript: new Markdown typography, Mermaid diagrams and full-screen preview, unified thinking, tool card, file link and shell row styles
- Excalidraw session board with Skeleton DSL, coordinate-grid screenshots and upgraded Mermaid
- Select transcript text to annotate in place; annotations enter the composer as editable quote chips that jump back to the source
- New usage stats: usage ledger, pricing with multi-currency, quotas and balances, monthly heatmap, filterable breakdowns and charts, plus direct provider quota adapters
- New model tools extension: model_list, generate_images and classify with image generation cards
- New daily notes: light rich text and sidecar comments, integrated with the scheduler
- New local scheduler: persistent ledger, Attention Inbox and worktree merge/cleanup loop, renamed to Piggy in the UI
- Cross-session collaboration with five workspace isolation levels, managed worktrees and A2A messaging
- Rebuilt subagent pipeline with a Subagents Bar above the composer
- Rebuilt terminal: Go-native PTY cursor, wait and control keys, and quote-to-chat from the context menu
- New context tools: GatewayBroker, requestId idempotency and full context reads
- New background work bar with preview and stop that shows what is being asked, plus subagent/dispatch/terminal/image grouping cards and preview dialogs
- The gateway manages its own lifecycle with a local control channel; tasks keep running in the background after closing the window and resume on reopen
- External sessions are follow-only and never written to; self-interrupted turns work after restart
- Notifications support sound chimes, volume and mutually exclusive positions, with click-through overlay
- Maximize button supports the Windows 11 snap layout menu
- Terminal, subagents, cross-session collaboration, scheduler, daily notes and model tools ship as Beta and off by default
- New design token window, Designlab entries merged into three groups, font sizes, icon sizes and weights moved into tokens
- Markdown defaults to Geist with inline code following the body font
- Numbers roll on change and units cross-fade

### Improved

- Faster transcript and long history: incremental per-turn timeline updates, tool arguments parsed once, only the open tail of long replies rewritten
- Incremental disk session projection in the gateway, session index scans only new entries and bulk tool output reads on demand
- Service snapshot broadcasts coalesce queued requests and running sessions stop recomputing full snapshots and progress
- Workspace file tree, session search, context preview and terminal port scan drop repeated full recomputation
- Sidebar rebuilds, status sync, chime synthesis, tray icon and runtime extraction move off the UI and startup main thread
- Theme tokens consolidated: font sizes, spacing, radii, shadows, state colors and motion primitives unified, list row spacing and sidebar outer margins aligned
- Quote cards use raised surfaces with a double-quote icon; external session copy trimmed and the continue-from-here action removed
- Tool cards and inline images no longer leak across sessions, and interleaved tool arguments and text no longer drop text
- The hide-thinking toggle applies to the session timeline; after an aborted or failed turn the next tool group is no longer marked stopped
- Tool step file icons match file links by suffix, and inline file and web link icons scale with font size
- Switching between single and multi-line composer no longer spawns queued messages or notices, and changes above the composer no longer rebuild it
- Fixed annotation crashes on empty aborted replies and oversized screenshots now fit the lightbox
- A batch of UX fixes for scheduler submission, daily note undo, board quote chips, terminal interrupts and read-only upgrade tools

## 0.5.4

### Added

- Fork a session before user messages and restore draft text
- Keep recent session panes alive for flicker-free switching
- Show a globe icon before web links

### Improved

- Quoted popover session icons match the search panel
- The settings diagnostics row is removed, keeping the getting-started guide
- The About and Support entries in settings are trimmed
- Remove the tooltip from tool step summaries
- Tool step diff chips align left
- The gateway takes over newly forked sessions

## 0.5.3

### Added

- Session tree (/tree) panel, openable as a dialog from the sidebar menu
- Confirm before double-click switching, with an optional summarize choice in the confirm dialog
- Fork a session from a reply, plus a new /clone command
- Run shell commands directly with ! and !!
- New /export slash command
- Turn minimap in the transcript, with a row flash on jumps and a smooth scroll-to-bottom glide
- Sent messages fly from the composer into their bubble
- Auto-load older messages after reaching the top
- Transcript rows enter bottom-up
- Context metrics show cache write ratio with two decimals
- Auto-rename defaults to the default model with low thinking

### Improved

- Smoother single-to-multiline and height-growth transitions in the composer
- The fork button moves to the left of copy at the end of assistant messages
- Cache hit rate moves into this session's cache write cell with two decimals
- Parallel tool rows drop the "running" label and space the count on both sides
- Keep following the end when new messages arrive at the bottom
- User and queued message rows stick to the transcript bottom
- Minimap ticks and nav buttons align on one axis
- The sidebar can delete an idle open session, and the archive entry moves after the session tree
- All icon buttons use the ghost style
- Recently detached idle sessions stay alive
- The check updates button in settings uses the primary variant

## 0.5.2

### Added

- Search with no matches uses a unified centered empty state control
- The landing page footer keeps only GitHub, Changelog, and Issues, with adjusted hero screenshot alignment
- The sidebar pin drop zone has its own placeholder and blur hint, and sessions can be dragged into the archive area
- The top bar path breadcrumb uses secondary text color and supports click-to-new-session

### Improved

- The changelog dialog matches the settings dialog size
- Queued message actions are always visible, and reorder buttons show only the available direction without empty placeholders
- All code panels indent with two columns
- Aborted turns show a danger-colored notice
- Page-level empty state descriptions wrap evenly without a lone last-line character
- In-app empty states center in their container, and the no-session-selected copy is corrected
- The attachment button is always visible and disabled per scenario

## 0.5.1

### Added

- The landing page is redesigned with light and dark themes, native rendering, and multi-platform downloads
- Selected items in the sidebar and lists use a native segmented-control raised style across themes
- Paths and long titles elide in the middle with full-text tooltips, and the tab strip scrolls sideways
- Layout tightens when space is short, and sidebar scrolling no longer flickers

### Improved

- Navbar icons share one size, spacing, and order, with a divider after scrolling
- The hero screenshot lifts on scroll, and the architecture diagram uses lossless WebP
- The file reader hides its code minimap when narrow
- The tab strip arrow moves outside the scroll area and uses a quiet button style
- R2 mirror sync now runs before GitHub latest switches

## 0.5.0

### Added

- Queued messages support in-place editing, drag reordering, and move up/down; long queues collapse, and row actions appear on hover. Drafts persist with prompt stashing, historical sessions can drop drafts, and the sidebar shows draft state
- Typing or pasting outside a text field in the transcript forwards into the composer; requests arriving mid-composition wait before taking over the input card
- Sent images display immediately and can be previewed; failed attachments stay in the composer for retry
- Tool cards merge input and output into one card colored by content type, the copy button appears only on hover of its block, and the jump-to-bottom button shows run duration
- The ask tool becomes a blocking call whose answer returns to the model as a tool result; ask calls still render as tool rows
- Geist and Geist Mono are bundled and set as defaults; Markdown body defaults to Geist Mono with 1.6 line height
- Empty states are unified app-wide with Kubai two-tone icons, skeletons, and error mapping
- Workspace Git diffs can ignore whitespace changes; the file preview editor gains a code minimap, and clicking a file in the Git tree scrolls the diff list to it
- The terminal context menu adds "Cite to chat"
- The settings header refresh button now restores page defaults after confirmation; About merges into general settings and the conversation group moves to appearance
- Auto-update supports dl.pipiggy.com dual-source fallback and incremental updates
- The landing page is rebuilt: the title becomes "A native desktop app for Pi / Pi 的原生桌面端" with scroll-synced narrative, a single product image, and an FAQ; it uses fixed dark appearance and picks language from the browser

### Improved

- The notice close button moves to the card's top-right corner and action buttons use solid accent styling
- Code blocks and the editor share a 1.6 line height; tool summaries and invocation rows use body typography
- Sidebar hover buttons and status icons are unified and enlarged one step; the compact-now button uses the accent color
- Large-change notices in the workspace show once per comparison scope

## 0.4.5

### Added

- The sidebar drops its outer frame and picks up the window glass background; under glass material, selected items use a translucent accent color and hover uses translucent white, and the settings page matches the main window style

### Improved

- The root node becomes transparent when the material is active, dropping the soft inner shadow along glass edges; main-area glass edges are built from shadows instead of solid borders
- Titles under glass fade with a mask, group headers are transparent, and the main area uses a light thin border
- Icon sizes are unified to 12, 14, 16, 18, and 24, and static and project icons match the stroke width of animated icons

## 0.4.4

### Added

- Session history pages by turn: scrolling to the top loads earlier turns page by page with 「加载更早的轮次」, and the history page merges with live progress on an ordered baseline
- The context stats panel adds steps per turn, average TPS, and cumulative cache hits; the preview detail corrects source buckets, historical tool argument summaries, and bucket totals, and aligns popover spacing, default width, collapse animation, icons, and the refresh button
- Session context menus can copy the session ID

### Improved

- Session snapshot revisions are monotonic across runtimes and stale snapshots are dropped whole; deleting an open or running session is disabled and idle sessions are evicted; slight drags on a sidebar session row still select it
- Context compaction timing starts from the start of compaction; the About page feedback toast uses a jump icon
- The Pi core page removes the default tools item, unifies text input width, and makes check-for-updates the primary button

## 0.4.3

### Added

- The context preview is rebuilt: it lists each item the model actually reads with its original text and apportioned tokens, and counts buckets by the actual usage of each response; tool definitions render as a parameter table with a preview and raw toggle, size grouping with share bars, collapsible lists, and a draggable split width; after compaction, a context edit, or a system prompt change it compares against the previous request, marks increases and decreases in the legend with up or down arrows, and shows per-item and total deltas in the hover detail
- Extension command invocations are kept as transcript entries, and extension notices join the in-conversation plugin notice rows; error toasts can copy their title and body in one click
- Panel tabs get a right-click menu to close others, close to the right, or close all; the file tab scrollbar sits at the bottom
- The Pi core text settings (HTTP proxy, shell path, shell command prefix) use a single save button in the title bar that appears once something changes

### Improved

- The connection error notice joins the notice bar above the composer, matching the notice style in danger color and keeping its retry button
- Renaming a session replays the roll-up sweep animation on the title bar
- The context preview dialog matches the size of settings pages; usage refreshes after each message or tool result during a run, freed tokens after compaction use the measured diff from entries after the previous request, and with auto compaction off the reserve counts as 0 and its space joins free
- File preview resolves shorthand paths to a workspace file by unique suffix match; host calls for the terminal and browser are isolated per session, so background sessions no longer open the panel
- The onboarding guide row on the About page uses a trailing jump icon on the row itself

## 0.4.2

### Improved

- When a session is held by the TUI, the notice bar now matches the extension update notice, with a warning icon on the left and Take over session on its button
- The version and platform badges on the About page move below the Piggy name as a subtitle; the extensions page drops its Open folder button, and Pi core settings drops its Open file button while keeping the config path

## 0.4.1

### Added

- Session references are back in the native UI: typing `@` in the composer lists up to five matching sessions before the file candidates, excluding the current session, drafts, and subagents; picking one inserts a session reference link, adds a trailing space, and puts the cursor at the end with the composer focused so typing can continue. A sidebar session row can also be dragged onto the chat area to become a reference; the composer border highlights while dragging, and starting a drag no longer switches sessions first
- Keybindings are now recorded as a single key, with defaults derived per platform; the keybindings settings page gains a search field at the top that filters by name or current key and says so directly when nothing matches
- The extensions page fills three gaps: core built-in extensions are listed read-only in the Piggy group with a core mark and disabled switches, and the gateway rejects enable or disable requests for them; subagents, background tasks, terminal, and browser become experimental extensions, off by default in release builds and switchable on their own, and turning off the terminal or browser extension only removes its tools while the native panels stay; clicking an extension card goes straight to its settings page, command and tool counts expand in place, and the detail page title shows where its config file lives
- The Skills and Prompts settings pages support drill-in read-only viewing; drill-in pages slide and fade in from the sides, with no animation on first entry, matching ordinary settings pages
- Persistent session notices move to a notification stack at the top right, while transient toasts stay pinned to the top center; the system notification switch now controls only OS desktop notifications, and in-window notices are shown independently, so turning system notifications off still leaves them in the window
- The ask experience matches the new styling: the ask board gains multi-select badges and number keycaps, and multi-line options align to the top; answer cards show the question number and answered count, chosen options as chips, and a custom answer as a full-width text block; attachments show an icon matched by file suffix, single-select excludes a custom answer while multi-select can combine, and deleting one attachment also drops its staged gateway copy
- The About page is reorganized into a version banner plus two groups: the banner shows the app name with version and platform badges and an update button when a new version exists; the Runtime group shows the local gateway service status and address, replaces the environment setup entry with opening the onboarding guide, and holds the auto-update switch; Project and support links to the GitHub repository, the changelog, Copy version and diagnostics, and Licenses and credits, and the copied text includes version, platform, build date, gateway status and address, and Node and Pi versions
- Local Pi compatibility drops to 1.7.0 as the minimum, and the Pi SDK moves to 1.10.0: below 1.7.0 the preflight reports the upgrade separately and first-run setup offers an in-place upgrade, via `pi update` for managed installs and npm for global ones; with no local Pi, first-run setup now installs managed via the official pi.dev install script, passing the registry through to the script's npm step on mirror setups
- A minimal marketing landing page (Astro) is added and deployed with GitHub Pages

### Improved

- The chat content width defaults to 832, and the session branch dropdown is removed from the title bar
- The workspace file panel and Git diff use a two-space tab size; close-style buttons uniformly use CloseButton across the ask board, banners, attachments, the queue, the sidebar, tabs, and notifications
- The stop button is now a solid square with no frame or motion, turning danger-colored on hover in the sidebar; the subagent stop icon grows to 16 and aligns to the right edge of the time column; session reference rows use the conversation icon and the default text color again
- The app icon is redrawn with weaker highlights and an inner stroke

## 0.4.0

### Added

- First-run onboarding is now a five-step scripted flow: welcome, environment, model access, appearance and sidebar, and the first project, with a preview on the right that follows the step; when an existing Pi environment is found, the environment step is skipped and the flow runs in four steps. The page reads and writes the provider and session APIs directly and no longer falls back to the old checklist when unfinished
- Extensions are grouped into Piggy extensions and Pi extensions, and enabling or disabling on either side is isolated both ways: an extension disabled in the Pi TUI can still be enabled in Piggy on its own. Each group shows its command, tool, setting, and diagnostic counts, and extensions disabled in the TUI are marked
- Extensions can carry state: a status strip above the composer collects extension notices and status lines, can be collapsed and closed, and lists every item when expanded
- Changing extension configuration now says a session reload is needed; during a streaming turn the reload waits until the turn ends, and Reload session applies it right away; an extension error shows the extension name and event in the status strip
- Extensions can emit controlled cards, and details.piggyUi is rendered as a card; an extension's workingMessage now appears in the activity line at the bottom of the conversation
- The ask board matches the single-select panel and accepts attachments, extension dialogs and notice_card reuse the notification UI, and a new Diff Audit extension provides /diff-audit to summarize Git changes in the working tree as an audit card
- Closing an ask is no longer a plain cancel: it is stored as declined and the refusal is written back as a tool result the model sees on its next turn; declined or answered asks no longer pop up again
- On Windows, sessions run the PowerShell tool when Git Bash is not found, and Git for Windows is no longer installed; onboarding treats PowerShell as an available shell
- The commit-message card in the workspace now appears attached to the right of its row 600ms after hover instead of taking up space and covering the list

### Improved

- Answer records use an icon title with prompt and answer on two lines, separated by a hairline; unanswered asks show as skipped, and the other options still expand. The ask board and extension dialogs drop their small headings, and prompts get a question-mark icon
- The thinking row's timer no longer freezes at 0s, and a running turn no longer marks its tool group as interrupted
- The file and Git trees gain indent guides and a hover background, directory icons become outlined, hovering a commit row shows its full message, and inline padding is removed so guides line up with the parent arrows
- Folding a large diff shows a toast instead of an inline note, and the diff card title row gets tighter left padding; the left-column drag handle becomes an overlay that takes no width, and the main area's top border runs unbroken
- Settings panels share one expand animation; the model list is fully virtualized and capped at seven full rows, cards grow with their content instead of scrolling inside the card, the scrollbar hugs the panel's inner edge, and provider editing moves into the more menu
- Close buttons are consistently borderless with no background, gaining a red background and a white icon on hover; panel spacing returns from 4 to 6

## 0.3.11

### Added

- A context-usage ring appears left of the model name in the composer, showing the used share of the current model's window; it turns amber near the auto-compact line and red past it, sits small at rest and returns to full size on hover. Its tooltip has two rows: context usage, and the latest response's time to first token, output speed, and cache hits
- Clicking the ring opens the context popover: a segmented usage bar plus a two-column legend split into system prompt, built-in tools, memory, MCP, skills, and messages, plus free and reserved. Hovering a group dims the rest and pins that group's breakdown on the right; clicking opens that group's raw-text preview. The popover footer shows how much room remains before auto-compact, an over-line warning or the auto-compact-off state, with a Compact now action
- The popover gains a This session section: input, output, cache read, and cache write counts, with the session cost shown at the right of its title row

### Improved

- The system-prompt raw preview no longer includes the memory and skills sections, matching the segmented accounting, and its title bar no longer repeats the token count and share
- Toasts are pinned to the top center of the window and no longer drift sideways after one closes; clicks on controls below are no longer swallowed by the toast strip area
- The close buttons of the context preview, changelog, and settings dialogs are now borderless and background-less, gaining a light background only on hover
- The compacting state in the context popover uses short copy with a ring loading indicator

## 0.3.10

### Improved

- The light theme palette is reworked: the main area and sidebar move to a pure white background, cards and control surfaces step down one tier to restore the contrast between them, borders and secondary text go slightly deeper, and the cyan and warning colors are recalibrated to the dark theme's contrast; the dark sidebar background now aligns with the main area background, so sidebar and main area no longer show a color seam
- The splash screen background now uses the main area's background color, matching the surface after startup so there is no color jump into the main window; the overall page padding tightens from 6 to 4
- Resizing the sidebar and the workspace file tree by dragging now lands exactly where released, with no jump-and-settle after releasing the pointer
- Folder name text is clipped horizontally only, so letter descenders (the tails of g, y, p, and the like) are no longer cut off top and bottom
- Toast action text drops its bold weight and matches the weight of the notice body

## 0.3.9

### Added

- Renaming a session now edits in place inside its card: the title turns into a text input where the rename is triggered, Enter or clicking away commits and Escape cancels, instead of taking over a separate row at the bottom of the sidebar; deleting a session now uses a destructive confirm dialog that names the session, instead of a delete-confirmation strip pinned to the sidebar bottom
- In the light theme, inbox session cards gain an accent outline on hover and when selected, so their state no longer relies on background change alone; the dark theme is unchanged

### Improved

- The composer completion panel is now the same width as the input card, with no extra inset on its content

## 0.3.8

### Added

- The sidebar footer is reworked: the avatar menu is gone, Settings and New folder sit side by side on the left, and the update entry moves to the right as an accent-colored text pill; theme switching and reconnect from the old avatar menu are already covered by the Settings page and the top disconnect banner, so they are removed along with it
- A tool group left unfinished by an abnormal interruption is now labeled "Interrupted" in its title, kept distinct from the "Stopped" label used for manual stops; an unfinished turn still running elsewhere and not yet taken over is not mislabeled
- Search-tool detail rows show the real tool name: the summary row still counts them under search, but each expanded step now uses the actual name (grep, find, ls, and so on), matching other generic tools
- Settings menu order adjusted: Core moves before Models, and Extensions moves before MCP

### Improved

- Tool calls in history that have lost their turn context no longer stay stuck in a running state and settle as soon as the turn is interrupted; tool-group durations now uniformly show hours, minutes and seconds, switching to hours past the one-hour mark
- Opening a session with the first message no longer rebuilds the whole transcript list, and sending scrolls straight to the end that includes the new message
- Entering inbox mode now expands only the Working group; the Archived group no longer expands by default
- Toast action text now uses the primary color

## 0.3.7

### Added

- Closing a terminal or browser panel now asks first, and confirming really closes the terminal session or browser tab instead of just hiding the view; destructive confirm dialogs gain a red triangle warning icon in the title, and the panel close buttons share the window-control hover style
- Notices are graded by type (success, warning, error), and Toasts move to top-center with a width that hugs their own content, no blur effect, and one step smaller icons and text; archiving a session now carries an Undo action on its notice, so a mistaken archive can be restored right away
- The performance metrics bar toggle persists in user preferences and defaults to off, so it keeps your last choice across restarts instead of needing to be turned off every time
- The in-progress retry row is reworked: the summary copy and attempt-count dots read more clearly, and the spinning arrow now turns in the same direction the retry points

### Improved

- Sending a message now appears on screen immediately instead of waiting for the server round-trip; sending while a turn is still running queues the message instead of rejecting it
- Tool-call and search summary rows get corrected wording: tool summaries keep their verb and drop the English count suffix, search summaries keep their original count wording, and Chinese numerals get a space from neighbouring text
- The "in progress" sidebar group is renamed "Working" and expands by default in inbox mode
- Text buttons across the app fully migrate to the tactile variant — small for regular buttons, medium in confirm dialogs — with unified weight, shadows tightened to the final font size, and the redundant button variants removed

## 0.3.6

### Added

- Consecutive model retry failures fold into a single row showing the attempt count and the last error summary once recovered, instead of streaming line by line into the transcript; repeated same-kind notifications merge into one row with a count badge centered on the notification row, reusing the diff chip style
- The piggy-logo splash screen is back, covering gateway startup and the first paint; the theme mode is cached locally so the splash and first frame render directly in the user's theme instead of flashing the default palette
- The piggy logo now uses a new SVG as its single source: the app icon, title bar, Settings and notifications all switch over, staying crisp at every size

### Improved

- Startup launches the gateway directly and only runs preflight checks after a failure, so cold starts are faster
- When a streamed message finishes and switches to its persisted ID it reuses its original transcript row instead of reflowing the whole segment, so completion no longer jumps
- The Git diff list is now virtualized, keeping editor state only for visible rows and releasing it when a card collapses; the Git page no longer auto-expands the first file, expands with a smooth height transition, and hides the Git view entirely outside Git repositories
- Resource use is reclaimed over long sessions: the session cache keeps only the five most recently viewed sessions and releases the rest, and browser tabs recycle WebViews beyond four active ones by recency
- Performance metrics now report process CPU and memory plus UI response latency, including WebView2 subprocesses, and metric updates no longer drive repaints
- The Settings Pi source row drops its prefix and gains a full-path hover tooltip; the install path now shows on hovering the Pi logo
- The bundled Pi is synced to 1.9.1

## 0.3.5

### Added

- Settings' Core page gains a Pi Core update entry: compare the running version against upstream, update in one click or copy the manual command, and restart the core to apply an install instead of reopening the app; up-to-date, checking, failed and externally managed states all show on the entry row itself
- Inline-code file paths in replies now render as file links that open the file panel at the matching line; the link icon follows the file suffix and hovering shows the full path
- The session-complete reminder becomes its own switch under the system notifications master switch
- The model list's enable-all button becomes a refresh icon button that pulls the provider's latest model catalog

### Improved

- The About page's version row gains the piggy logo on the left; the Pi Core entry in Settings uses the official Pi logo without its frame at the same size, and no longer shows a check badge when up to date
- Fixed file-link hover underlines breaking at in-word underscores; hover tooltips now use the theme's default style
- The Models and MCP pages' left divider now runs edge to edge with no gap; focused search fields keep their plain border instead of lighting up nearby dividers

## 0.3.4

### Added

- The sidebar's per-project filter selection now persists in preferences and survives restarts; filtering is keyed by project path so same-named projects stay independent, and a deleted project is removed from the filter at the same time

### Improved

- The divider under the search field in the project filter popover no longer lights up on focus
- The environment check page's title bar drops its title text, the Light button and the pin button, keeping only the window controls

## 0.3.3

### Added

- The update notes dialog becomes a version list on the left with the selected version's notes on the right, so past changelogs can be browsed by version
- The changelog now ships embedded in the app instead of being fetched online
- The About page gains "Changelog" and "Environment setup" entries; the latter reopens the first-launch checks and returns immediately while the gateway is already running

## 0.3.2

### Improved

- Fixed an occasional "gateway failed to start: Cannot find module" error while an update installed: the gateway now runs from a per-version copy of its runtime, so in-place updates no longer affect it

## 0.3.1

### Added

- App updates now use the native update window from the mygo updater plugin
- The file panel supports multiple file tabs that can be reordered by dragging and closed with Delete; the browser and terminal tab bars gain the same drag-to-reorder and Delete-to-close support
- The Git and file panels can collapse their left tree, leaving more room for the main area
- Sidebar sessions and projects can be dragged to pin, reorder and unpin; dropping on the first row of a folder works too, and a dashed outline marks where the item will land
- The model picker gains Favorites and per-provider tabs at the top, searches across all providers, and can reset the current session's model and effort level to the defaults in one click
- Switching models mid-turn places the switch marker before the next user message or the first reply from the new model, and refreshes right away on success
- Menu icons switch to kubai motion, in a muted color when idle and lifting on highlight
- Toasts slide in from the right and fade out, while the rest shift up to fill the gap

### Improved

- Model toggles resolve per provider, so same-named models from different providers no longer interfere
- The model picker search box moves back to the top, with the provider tabs below it
- An unfinished turn no longer blocks opening a session; instead it explains itself and offers a takeover, with sending disabled until then, and the gateway aborts active turns on shutdown so no unfinished tail is left behind
- Settings General gains a Conversation group collecting rich text input, sidebar layout and in-progress grouping
- The Git and file panel collapse icon moves to the top left of the panel without its frame
- All reactive diagnostics reported by mygo beta.11 are cleared, so interface font size and mode switches take effect immediately

## 0.3.0

### Added

- The built-in terminal moves into the main area and switches as a peer of chat, files, Git and the browser; session rows hang terminals, browsers, sub agents and forks, each closable on hover
- The built-in browser opens in the main area, stays in the background by default and hands control back and forth on demand
- The top bar becomes a view segmented control, with Ctrl/Cmd + number to jump between views and tabs that wrap around
- Queued messages: what you send while a turn is still running waits in a bubble at the end of the chat, and Ctrl+Enter steers the first one right away
- Settings gains a Shortcuts page that syncs both ways with pi's keybindings.json
- A new built-in extension renames sessions automatically, and the extension settings page is rebuilt around it, with a way back from details
- The Models and MCP settings pages are rearranged, and the default model reuses the picker from the chat
- Destructive actions share a red-on-white style, and menus plus small icon buttons get animated icons
- New chat lines fade in from below, views slide in by direction, and backfilled history plays no animation

### Improved

- Opening the app lands on an empty session; retry and compaction phases show a stop button
- A background command that succeeds only records a notification; only a failure wakes the model
- The queued message row is trimmed to icon buttons, and the steer button becomes an up arrow
- Sidebar child tree lines and hover ghosts are fixed, selection follows the main area, and clicking a session returns to the chat
- Settings refresh silently after saving instead of jumping back to the top
- Extension details now have back and open icons, with end-to-end coverage
- The automatic startup check no longer reports that you are already up to date

## 0.2.9

### Added

- After an update installs, the first launch offers to show what changed; open the dialog to preview the changelog with a chapter outline on the left
- The settings navigation gets a search box at the top and an Open config file entry at the bottom

### Improved

- System notifications carry a high-resolution app icon, so Windows toast icons are no longer blurry

## 0.2.8

### Added

- The settings dialog grows to 1200 × 800 and its navigation switches to larger kubai icons; the Providers page becomes Models, and Skills and Prompt templates split into separate pages
- Windows gains a tray icon; clicking it brings the main window forward

### Improved

- The Models and MCP pages in settings are tightened up
- System notifications show the piggy logo without a large image in the body
- Long tokens in notices and error text no longer overflow their container

## 0.2.7

### Added

- Files and Git are now peer views taking over the main area, switchable from the top bar or with Ctrl/Cmd+1/2/3
- The file tree marks Git-ignored entries and can create files and folders, opening a new file right away
- The Git commit history area can be dragged taller, folds with animation, and its height along with the file tree width is remembered
- One notification stack in the top-right corner, now also reaching system desktop notifications; settings fill the gaps in notifications and extension scopes
- File and Git trees use disclosure arrows with solid folder icons, follow the interface font size, and gain tree lines and expand animation
- Providers and models settings are rebuilt with vendor and model icons filled in; MCP settings become a full workbench, and a model can be made the default in one step

### Improved

- Fixed duplicate user messages and queued edits leaking across sessions when sessions run in parallel
- Assistant footers appear only on the last message of a turn, a finished thinking block reads as thought, and an expanded tool summary highlights like a tool row
- The generating mark is gone from the top bar; session card status text and icons follow the interface font size, and the sidebar run timer no longer wraps during its width transition
- Git change cards expand with animation instead of rebuilding as a whole, and card actions are icon buttons; the More menus in the Git and Files views become flat icon buttons, with new-file and collapse folded into the file tree's More menu
- File reader headers use icon buttons throughout
- The selected-model check moves left of the favorite star, which turns yellow; OpenCode Go models are no longer mislabeled with the Anthropic icon
- Model tests use the link-2 icon, and settings search inputs are tightened

## 0.2.6

### Added

- Short sessions start from the top of the chat column and follow the end once they overflow

### Improved

- Draft session rows paint a solid backdrop with only a dashed border, and hover keeps the same color
- The fade at the end of a row skips the draft's dashed border and the session row backdrop, with no vertical band
- Tool summary rows shrink and truncate their text, so running rows no longer overflow the chat column; the fold arrow on error notices sits left with the text
- The gateway reconciles file signatures when a listener is set up, so appends made right after it are no longer missed
- The sidebar fade narrows from 48px to 28px so titles stop being squeezed too wide, and the run timer sits next to the icon with an animated width

## 0.2.5

### Added

- The top bar gains a right-side Git changes and read-only file panel, viewable side by side
- Switch model and thinking level while a reply is generating; the marker lands before the first reply from the new model
- Search and new conversations now use the command palette, in one place
- Long pastes fold into a "Pasted N lines" block that expands in the composer; Ctrl+V renders as Markdown
- Your messages render as Markdown, with file and session references shown as icon links
- Settings gains a Project folders page: add and remove folders, custom project icons, pinning from both entries
- In folder mode a parent session folds its subagent sessions, with tree lines aligned to the fold arrow
- Settings can turn off the rich-text composer

### Improved

- Running tool rows shimmer instead of spinning a ring and flip their text when done; turn status and background tasks shimmer too
- Sidebar and palette times share one compact format within 3 characters; pinned sessions show project icon, name and time
- Session rows and inbox cards fade out further with a solid gap; the archive button appears only on hover
- Composer text is vertically centered, single-line placeholders truncate to width, plain-text pastes parse as Markdown, and height follows the laid-out content
- The chat column caps at a pixel width, so dragging the sidebar no longer reflows it; window margins and panel gaps are uniformly 6px
- Sidebar type sizes and margins line up across both modes, hover and selection highlight text without bolding; the top bar reads as a project breadcrumb
- Dragging the right panel drops the middle divider, and full-screen expansion keeps the left sidebar

## 0.2.4

### Added

- Pick the default model and thinking level on the Providers settings page; new sessions start with them
- Choose the model and thinking level in a new conversation's draft; the choice applies before the first message
- Answer board questions right in the composer: send submits and moves to the next question, and your draft comes back when the board closes

### Improved

- The chat column defaults to 60% width
- Messages stack from the top and the scrollbar runs to the bottom; the scroll-to-bottom button sits centered above the composer and is smaller
- Extension notices, extension messages and model errors share one inline style without a card, with details on expand
- Stopped replies show a centered Abort divider

## 0.2.3

### Added

- Folder groups in the sidebar: collapse and expand projects by folder, and idle folders stop taking up room
- An inbox mode in the sidebar: unarchived conversations in one place, one click away from folder mode
- Forked branches sit under their parent task, so a family reads at a glance

### Improved

- Cleaner sidebar indentation and collapse motion, with no text clipped while a group expands
- No idle dots or letter badges, and no drift on inbox hover
- Status icons moved to the row end, with an icon entry for showing more
- Drafts reach disk on a delay, so switching conversations stays responsive

## 0.2.2

### Added

- An update button at the bottom of the sidebar: download a new version in one click, watch its progress in the ring, then click to restart and install

### Improved

- About describes the update status in words (not checked, checking, available, downloading, downloaded, up to date, check or download failed), with a progress bar and percentage while downloading
- The update status refreshes as it checks, downloads and installs, without reopening Settings

## 0.2.1

### Added

- In-app updates: Settings → About can check for, download and install a new version, and with Auto update on the app downloads it at launch; updates are signature-checked

### Improved

- Internal names, environment variables and data folders are all piggy now; data from the pig days is no longer read
- About shows the real version, and the update status refreshes as it changes

## 0.2.0

### Added

- The app is renamed piggy, and its data folders are now `~/.piggy`, `%APPDATA%\piggy` and `%LOCALAPPDATA%\piggy`
- The client now uses Go and mygo native GPU rendering instead of Electron and a web engine, so it starts faster and uses less memory
- The interface is available in English and Simplified Chinese
- First-run setup checks for and installs the local Node, Git Bash and Pi
- The composer edits Markdown as you see it; the completion panel floats above the composer and you can pick commands and files with the arrow keys
- Mermaid diagrams render natively in the transcript; edit tool cards show a diff view, and read and write cards show line numbers and code highlighting
- The image lightbox can zoom, pan and show a filmstrip
- You can drag the sidebar to resize it, it animates when it opens and closes, and folder groups can collapse
- Settings is a two-column dialog for providers, MCP, extensions and skills

### Improved

- Window controls are drawn by the app, can keep the window on top, and ask before closing while sessions run
- The Windows installer is now `piggy-setup-<version>-amd64.exe`; older versions do not update to 0.2.0 automatically, so download and install it by hand

## 0.1.21

### Added

- Attachments in a sent message now render as chips; sending only images no longer shows the image caption
- When a new message arrives, the whole list glides up instead of jumping to the bottom in one frame

### Improved

- Toasts are centered with the top-bar view switch, and the expand button no longer shifts right after the sidebar collapses; long text stays on one line with an ellipsis
- The Q&A panel floats above the composer, so the transcript no longer moves up when it appears
- The command palette has a fixed 280px height and fills it with a skeleton on first load, so it no longer jumps when results arrive
- Added/removed line counts roll when they change
- Shimmer text truncates to the container width, so no half character is left at the cut
- The read-tool code card gets its surface color
- Elapsed time no longer reserves extra width, leaving no gap between Thinking and the seconds

## 0.1.20

### Added

- Attachments dropped into the composer are inserted as a chip at the caret and can be mixed with text; files show an icon and size by extension, images keep a thumbnail; deleting the chip in the text puts the file back in the attachment bar, and removing the attachment also removes the reference
- Commands and @ file references in a sent message now render as chips instead of plain text
- Tables in the conversation scroll inside a capped height with the header pinned to the top and only the body scrolling sideways; the full-screen preview pins its header too
- Context usage is folded into the "This session total" card and the composer no longer shows a context ring

### Improved

- Opening a session jumps immediately, and history and scroll position are cached per session, so you come back where you left
- A batch of layout shifts is gone: skeletons, onboarding, the disconnect banner, header switching, the task panel, the file panel, the attachment bar, settings forms and the archive table no longer resize once content arrives
- The sidebar got one selection scale: selected is a fixed `#EDEFF9` in light and `#1A2143` in dark, hover takes half of it, and the selected card gains a hairline in light mode; row action buttons are text again and sit on a fade in the card color, so long folder names no longer collide with Settle or leave a color patch
- A list drag needs 6px of movement, so a click with a shaky hand no longer picks the card up
- Rows in the project filter popover are 32px tall, its trailing icon buttons no longer hug the edge, and its hover tooltips that covered project names are gone
- The toast sits centered at the top of the whole window and wraps long messages up to three lines
- Tooltips use the same solid color as the scroll-to-bottom button; the notice about another client running the session joins the top banner row with the disconnect and archive notices
- The accent is `#5E6AD2` again with hover and text colors derived from it; small buttons drop to 24px, and the attachment button and model picker are both 28px
- The transcript minimap only responds along its strip and no longer sits over the text; an aborted turn is marked with a solid square like the stop button
- Streaming tables no longer flicker as rows grow; edit diffs scroll inside the code area and the gutter no longer bleeds into the message
- The startup screen preloads body and code fonts, so first paint no longer switches fonts
- A separate development instance can run alongside the one you normally use

## 0.1.9

### Improved

- The "Updated to" notice now appears after the startup screen ends instead of over it
- The Prompt templates page in Settings is now called Prompts, in both languages

## 0.1.8

### Added

- Ctrl/Cmd+K searches sessions and Ctrl/Cmd+N creates a session from inside the composer too
- Existing sessions with unsent text now show the draft marker in the sidebar; draft session cards have a warning tint, and hovering one offers a one-click discard
- The context usage card shows the session cost, and cumulative usage is grouped under "This session total"
- Single-choice options in the question panel have a radio circle
- The copy, sidebar toggle, and new session buttons animate their icons on hover

### Improved

- Questions are more reliable: a question loaded from history now shows the question panel, the "waiting for you" marker, and the notification; answered historical questions no longer count as pending, scanned pending questions only mark the sidebar without a notification, and a session never loaded that stops on a question is flagged in the sidebar too
- Choice questions in the question panel can be submitted once picked, IME composition no longer triggers them by mistake, and stashed drafts are kept per session
- After a disconnect the client keeps retrying with backoff, retries at once when the network returns or the window regains focus, and re-attaches background sessions after reconnecting
- Installing an update asks first when sessions are running; closing the window while a session runs is confirmed the same way, and only one app instance can run
- The Changes panel compares against the remote default branch, and with no remote it shows only uncommitted changes
- After pressing Up to recall history in the composer the cursor stays at the start, so repeated Up keeps going back; Ctrl/Cmd+B now only bolds and no longer toggles the sidebar as well
- The context usage card shows million-level token counts in M, and category names are left-aligned
- A tool group with a single thinking block drops its outer card, and its title shows the thinking time without repeating the duration
- The Back to bottom button follows content height changes, and expanding content at the bottom keeps the view pinned there
- Tool row targets no longer show a hover tooltip; table previews drop the inner card, and the dialog shrinks to the table width and stays centered; the dashed underline on sidebar folder links appears on hover; session cards that are working are dimmed one step and restore on hover
- Fixed a race where file watching was not ready before the reply was sent, so content appended right after the reply was missed

## 0.1.7

### Improved

- The live turn status no longer sits on its own line under the transcript; it is written into the row that is currently running, beside the elapsed time and output tokens, so it scrolls with the content it describes
- New messages fade in from below and user messages lift slightly, while opening an older session shows no animation; status text slides as a whole when it changes, and tool counts and tokens step one digit at a time
- The Changes section in the summary panel no longer lists every changed file: expanded it shows two lines, one with the branch and how many commits ahead and behind, one with the file count and a bar of added against deleted lines, so the size of the change reads at a glance
- A user message with attachments no longer shows a block of file paths below its text, and the message shown when you send stays put instead of redrawing once the stored copy arrives
- One version no longer produces two Releases on GitHub

## 0.1.6

### Improved

- The desktop app now runs on Electron 45, with a newer Chromium
- File changes in tool calls redraw only the lines that changed while streaming, so long diffs scroll and grow more smoothly
- Markdown in model replies closes several ways around sanitizing, and handles links and HTML more strictly
- A composer line that starts with an abbreviation such as "Ms." or "Dr." is no longer turned into a numbered list
- The networking used to reach model providers and the local gateway is updated to versions with security fixes, making it more robust against malicious or malformed server responses

## 0.1.5

### Added

- New Prompt templates page in Settings: global and project templates are listed separately, with create, edit, preview, delete, and an enable switch inside the page; extra folders or single .md files can be added as scan paths, and typing /name in the composer runs a template
- General settings now cover Pi's global configuration: steering delivery, prompt cache warming, image resizing, context compaction, network and retries, shell environment, thinking budgets, default tools, and Codemode; changes are written straight to Pi's config file
- Appearance adds Hide thinking blocks: with it on, the transcript no longer shows the model's thinking section, and the status bar still reports thinking
- Each model can set its own compaction reserve and how much recent context to keep after compaction; leave them empty to follow the general setting
- The summary panel gains a Changes section: branch, comparison base, commits ahead and behind, plus added and deleted lines per file and untracked files; it refreshes when a turn ends and when the window comes back to the front
- The working folder in the summary panel is a dashed link; click it to open the folder in the file manager

### Improved

- While the sidebar, file tree, or summary panel expands, collapses, or is dragged, the transcript column and the file viewer keep their width and relayout once at the end; collapsing no longer moves the navigation, the content slides over it, and controls on the right no longer slide in from outside the window
- Opening and closing the summary panel no longer makes the transcript drift up and down, and a transcript pinned to the bottom no longer paints an old position for a frame; the animation no longer restyles the whole page every frame, so it runs noticeably smoother
- The file tree is a permanent collapsible panel, so switching files no longer recreates the viewer; the summary panel slides in from the right edge with the same easing as the sidebar
- The summary panel shows only the folder name, with the full path in the hover tip, and the environment section shows the folder name when collapsed
- Settings text fields and selects share one width, long values end in an ellipsis with the full text on hover, and controls spell out their default, such as Default (Inter Variable) or Default (auto)
- Settings search finds Pi options; a hit opens Advanced and scrolls to that option
- Secondary form fields in Settings fold away: the MCP auth provider and exposure, per-model sampling parameters and request headers, and the source of a plugin
- Changing skills, templates, plugins, or Pi settings updates the composer's slash completion right away instead of waiting for a new session
- The image viewer's paging and close buttons are solid with white icons, and a long caption now truncates only the file name

## 0.1.4

### Added

- Images open in a full-window viewer: dark backdrop, images as large as they fit, and arrows, trackpad swipes, and arrow keys to page through all images in the same message, tool output, or composer

### Improved

- The About page keeps release notes and GitHub links in the About card, and release notes open in a dialog; the update-complete notice opens them directly
- Settings: Skills is now called 技能 in Chinese, the Archive item no longer shows a count, and the search box matches the sidebar toolbar
- Dialogs and confirmations have more breathing room, so text previews no longer feel cramped
- The close button on notification cards moved to the top-left corner
- Hover previews of tool screenshots lose their white frame, and the extra-image count sits left of the thumbnails

## 0.1.3

### Improved

- On Windows, Restart to Update now installs silently and reopens the app on its own, with no installer window and a much faster restart
- Later updates download only the parts that changed, so downloads are faster

## 0.1.2

### Added

- New Workspaces page in Settings: add, pin, and remove project folders, open them in the file manager, and set project icons and colors; click Delete to remove only the folder, hold it to delete its sessions too
- New Shortcuts page in Settings: every shortcut in one searchable list, also reachable from settings search
- New Plugins page in Settings: see the readme, tools, commands, and source of built-in, local, and project pi extensions; turn local and project extensions on as needed, and turn built-in plugins off

### Improved

- Much smaller installer and UI assets, and a faster first screen at startup
- Project letter icons are the same size in the sidebar, search, fork cards, and Settings

### Fixed

- Animations work again in the installed app: sidebar collapse and expand, the right rail sliding in and out, and sending a message

## 0.1.1

### Other

- No feature changes; verifies in-app updates from 0.1.0

## 0.1.0

### Added

- First-run setup: name and avatar, appearance, favorite models, and your first project
- New About page in Settings: version, update check, auto-update switch, and release notes
- In-app updates on Windows; restart to install once downloaded
