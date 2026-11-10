---
name: DeviceHub
description: A quiet workspace for real device tasks; implementation design record.
colors:
  canvas: '#f4f5f2'
  surface: '#fff'
  ink: '#202a25'
  muted: '#5c6860'
  line: '#dce2db'
  accent: '#256247'
  accent-soft: '#e8f1e9'
  chrome: '#f9faf7'
  code-surface: '#fcfdfb'
  primary-hover: '#1b5139'
  secondary-ink: '#314d39'
  secondary-hover: '#edf3eb'
  danger-surface: '#fff1ef'
  danger-ink: '#a73531'
  danger-line: '#f0d6d1'
  input-line: '#cfd9cc'
  input-hover-line: '#8ca68f'
  nav-selected: '#e6eee3'
  nav-selected-ink: '#24543a'
  nav-hover: '#edf1e9'
  running-ink: '#326845'
  running-surface: '#e8f2e8'
  queued-ink: '#7c632c'
  queued-surface: '#f9f2e2'
  succeeded-ink: '#3c7050'
  succeeded-surface: '#e9f2ec'
  failed-ink: '#a34239'
  failed-surface: '#f9ece9'
  unknown-ink: '#96651d'
  unknown-surface: '#fff3da'
  status-online: '#36784b'
  status-off: '#8c968e'
  console-surface: '#203126'
  console-ink: '#d9e7d8'
typography:
  headline:
    fontFamily: '''Manrope Variable'', ''Microsoft YaHei'', ''PingFang SC'', sans-serif'
    fontSize: 28px
    fontWeight: 700
    lineHeight: 1.5
    letterSpacing: -0.7px
  headline-mobile:
    fontFamily: '''Manrope Variable'', ''Microsoft YaHei'', ''PingFang SC'', sans-serif'
    fontSize: 23px
    fontWeight: 700
    lineHeight: 1.5
    letterSpacing: -0.5px
  title:
    fontFamily: '''Manrope Variable'', ''Microsoft YaHei'', ''PingFang SC'', sans-serif'
    fontSize: 14px
    fontWeight: 650
  body:
    fontFamily: '''Manrope Variable'', ''Microsoft YaHei'', ''PingFang SC'', sans-serif'
    fontSize: 14px
    fontWeight: 400
  intro:
    fontFamily: '''Manrope Variable'', ''Microsoft YaHei'', ''PingFang SC'', sans-serif'
    fontSize: 12px
    fontWeight: 400
    lineHeight: 1.8
  control:
    fontFamily: '''Manrope Variable'', ''Microsoft YaHei'', ''PingFang SC'', sans-serif'
    fontSize: 12px
    fontWeight: 600
    lineHeight: 1.5
  label:
    fontFamily: '''Manrope Variable'', ''Microsoft YaHei'', ''PingFang SC'', sans-serif'
    fontSize: 11px
    fontWeight: 600
  metadata:
    fontFamily: '''Manrope Variable'', ''Microsoft YaHei'', ''PingFang SC'', sans-serif'
    fontSize: 10px
    fontWeight: 400
  code:
    fontFamily: Consolas, 'SFMono-Regular', monospace
    fontSize: 12px
    fontWeight: 400
    lineHeight: 1.9
rounded:
  tag: 4px
  badge: 5px
  field: 7px
  control: 8px
  icon: 10px
  surface: 12px
spacing:
  '4': 4px
  '8': 8px
  '12': 12px
  '16': 16px
  '18': 18px
  '20': 20px
  '24': 24px
  '32': 32px
  '36': 36px
components:
  button-primary:
    backgroundColor: '{colors.accent}'
    textColor: '{colors.surface}'
    typography: '{typography.control}'
    rounded: '{rounded.control}'
    padding: 11px 16px
  button-primary-hover:
    backgroundColor: '{colors.primary-hover}'
  button-secondary:
    backgroundColor: '{colors.surface}'
    textColor: '{colors.secondary-ink}'
    typography: '{typography.control}'
    rounded: '{rounded.control}'
    padding: 11px 16px
  button-secondary-hover:
    backgroundColor: '{colors.secondary-hover}'
  button-danger:
    backgroundColor: '{colors.danger-surface}'
    textColor: '{colors.danger-ink}'
    typography: '{typography.control}'
    rounded: '{rounded.control}'
    padding: 11px 16px
  input:
    backgroundColor: '{colors.surface}'
    textColor: '{colors.ink}'
    rounded: '{rounded.field}'
    padding: 10px 11px
    width: 100%
  navigation:
    textColor: '{colors.muted}'
    rounded: '{rounded.control}'
    padding: 12px 13px
    width: 100%
  navigation-selected:
    backgroundColor: '{colors.nav-selected}'
    textColor: '{colors.nav-selected-ink}'
  task-filter:
    textColor: '{colors.muted}'
    padding: 0 0 1px
  task-filter-selected:
    textColor: '{colors.accent}'
  status-running:
    backgroundColor: '{colors.running-surface}'
    textColor: '{colors.running-ink}'
    rounded: '{rounded.badge}'
    padding: 5px 7px
  status-queued:
    backgroundColor: '{colors.queued-surface}'
    textColor: '{colors.queued-ink}'
    rounded: '{rounded.badge}'
    padding: 5px 7px
  status-succeeded:
    backgroundColor: '{colors.succeeded-surface}'
    textColor: '{colors.succeeded-ink}'
    rounded: '{rounded.badge}'
    padding: 5px 7px
  status-failed:
    backgroundColor: '{colors.failed-surface}'
    textColor: '{colors.failed-ink}'
    rounded: '{rounded.badge}'
    padding: 5px 7px
  status-unknown:
    backgroundColor: '{colors.unknown-surface}'
    textColor: '{colors.unknown-ink}'
    rounded: '{rounded.badge}'
    padding: 5px 7px
  panel:
    backgroundColor: '{colors.surface}'
    rounded: '{rounded.surface}'
  compatibility:
    textColor: '{colors.muted}'
  code-editor:
    backgroundColor: '{colors.code-surface}'
    textColor: '{colors.ink}'
    typography: '{typography.code}'
    padding: 20px 24px
  console:
    backgroundColor: '{colors.console-surface}'
    textColor: '{colors.console-ink}'
    padding: 22px 24px
---

# Design System: DeviceHub

## Overview

**Creative North Star: "The Quiet Task Workspace"**

The quiet, task-first workspace is an implementation choice under the user's authorization to build the first local release. Warm near-white surfaces, graphite text, restrained green controls and aligned records keep execution state easy to inspect. DeviceHub remains a working name; this record establishes the built interface rather than a user-approved brand identity.


The existing code-led direction draws on research notebooks, library finding aids, technical documentation and editorial indexes. Direction seed 6 (`8ad49fea`) contributed rigorous alignment, short annotations and dense readable records without imitating printed paper. This scan merges that incumbent direction with `web/src/style.css` and sampled components in `web/src/main.tsx`; exact tokens below describe the implementation.


No approved raster composition or QUALITY BAR card exists. The initial finish review requested fixes; the later ship verdict covers only narrow headline reflow, programmatic selected controls and compatibility preview failure/staleness. This documentation pass performs source checks and makes no whole-surface approval claim.

**Key Characteristics:**

- Flat bordered working surfaces with a limited transient shadow.
- A compact sans-serif hierarchy and monospace execution evidence.
- Current state expressed through text, restrained color and programmatic control semantics.

## Colors

The palette pairs warm, lightly green neutrals with a deep green action accent. Frontmatter values are normative; the descriptive names below identify their uses.

### Primary

`accent` is the main action, link, caret and focus color. `accent-soft` is a declared CSS primitive; the built navigation and status components use their own observed surface colors. `primary-hover` deepens the main action on hover. This preserves the distinction between an available primitive and a color actually assigned to a component.

### Secondary

The semantic status colors support execution evidence: running and succeeded use distinct green pairs; queued and unknown use distinct amber pairs; failed and interrupted share the failed pair. The danger button uses its own surface, ink and border colors. These are state roles rather than additional decorative brand accents.

### Neutral

`canvas` grounds the workspace, `surface` fills panels, `chrome` fills navigation and the topbar, and `code-surface` separates editable or displayed scripts. `ink`, `muted` and `line` establish text and boundary hierarchy. Input boundaries, hover surfaces and selected navigation use the frontmatter's explicit component colors. The console reverses to a deep green surface with pale text so logs read as a distinct execution region.

**The State With Text Rule.** Use color with a readable status or action label. The task badges and connection indicators carry text alongside their colored marks.

## Typography

**Display and Body Font:** locally bundled Manrope Variable, followed by Microsoft YaHei, PingFang SC and sans-serif fallbacks. **Code Font:** Consolas, followed by SFMono-Regular and monospace. The Latin font is imported locally by the application; Chinese glyphs may come from the declared system fallbacks.

The type system is compact and practical. The page headline establishes the destination, while panel titles, button labels and smaller secondary records preserve a clear hierarchy. The root body size and the smaller introduction role are separate frontmatter tokens; many operational paragraphs use the smaller size with generous line height.

### Hierarchy

The standard page headline uses `headline`; it becomes (32px) from the wide breakpoint, (25px) at the compact-desktop breakpoint and `headline-mobile` at the mobile breakpoint. Panel titles use `title`. Forms use `label`, actions use `control`, and record details use `metadata`. Script content uses `code`; the console keeps the same size with a slightly looser line height (1.95). Mobile scripts and the console reduce to (11px). Branded lockup styling and login headings remain component-specific and are not a second display-font system.

Small secondary labels of (9–11px) remain in the current implementation, and the editor footer reaches (8px) on mobile. Record those as reviewable density choices, rather than a minimum type size for future screens.

## Layout

Desktop uses a fixed side rail (224px), a matching main-content offset and a topbar (68px high). The page centers within a maximum width (1600px), with padding (38px 36px 30px). The workspace pairs a flexible task area with a device rail (254px) across a gap (24px). The composer pairs its flexible editor with an assignment panel (320px) across the same gap. These are the current workspace expressions of the wider aligned-record grammar; new surfaces should derive their own composition from their content.

The spacing tokens capture repeated observed steps. The stylesheet also contains optical and component-specific values such as (15px), (21px), (23px) and (25px); it does not implement a universal four-pixel grid. The former provisional spacing claim of (48px) is removed from the shared spacing scale because its observed uses are element dimensions, not a repeated spacing rule.

At the compact desktop breakpoint (1200px and below), the rail narrows (200px), page padding becomes (30px 25px), and metadata columns reduce. At the stacking breakpoint (1000px and below), workspace, composer and AI grids become a single column; the device rail uses two columns, and secondary rail notes are hidden. At the mobile breakpoint (720px and below), the rail becomes a sticky top navigation, the main offset clears, the topbar becomes (43px high), and page padding becomes (25px 18px). Headings can wrap and the action follows the title block. Task records place the device beneath the task name and hide the desktop table header. The script editor retains internal horizontal scrolling.

At the wide breakpoint (1550px and above), page top padding grows (46px), the device rail grows (270px), and the workspace gap becomes (32px). Breakpoints are recorded in the sidecar because the frontmatter format has no breakpoint group.

## Elevation & Depth

Persistent panels, records, navigation and forms are flat. Fine borders, slight surface shifts, white space and the dark console establish regions. The only observed box shadow belongs to the fixed transient toast (`0 8px 24px #172e2426`); it does not define a lifted card family.

**The Working Surface Rule.** Keep persistent panels flat and separated by tone or a fine border. Reserve the observed shadow for the transient toast.

## Shapes

Working panels use the `surface` corner token, buttons and desktop navigation use `control`, and text fields use `field`. These are intentionally distinct: the former seed's generic control radius did not capture the field's actual radius. Badges use a smaller corner and colored status dots are circular. Device and runtime icons sit in softly rounded small tiles; the larger login illustration has its own local geometry. A fine border (1px) is the common container boundary.

## Components

### Buttons

Actions are compact, clearly labeled and supported by consistent SVG icons when useful. The primary variant uses the accent with white text, the secondary variant uses a white surface and a quiet border, and the danger variant uses its semantic pale red surface, ink and border. The frontmatter carries shape, type and padding; the sidecar includes exact border, state and motion rules. Small buttons use padding (8px 11px) and type (11px). Disabled buttons use opacity (0.55) and the not-allowed cursor. Enabled press state moves the button down (1px). Background and transform transitions last (0.15s).

### Inputs / Fields

Fields use a white surface, the field corner token and a dedicated quiet border. Hover strengthens the border. Visible keyboard focus uses an accent outline (2px) with offset (4px); the code editor draws that outline inside its boundary with offset (-3px). Fields remain full width inside their layout slot. Textareas resize vertically, and code textareas preserve script whitespace. Field errors use a text explanation; the compatibility error supplies a retry control.

### Navigation and Filters

Desktop destinations are full-width text and SVG rows, with a pale green selected background and stronger type. On mobile they become horizontal items with a selected bottom rule. Current destinations expose `aria-current="page"`, including the task destination during creation and detail views. Task filters, execution views and enrollment choices use pressed buttons with `aria-pressed`; the selected filter also has an accent bottom rule. Each retains the global visible keyboard-focus treatment.

### Status Chips

Status badges use a short readable label, a small current-color dot and a semantic foreground/background pair. They are descriptive chips rather than click targets. Running, queued, succeeded, failed/interrupted and unknown states keep their own observed assignments. Connection state similarly combines a colored dot with text.

### Cards / Containers

Panels are white, bordered and clipped to the surface corner. Internal padding follows the component's content: common working panels use (24px), while several settings and AI panels use (25px) and mobile uses (20px). Do not turn every value into a universal panel-inset rule. Task rows are flat interactive records separated by fine lines; hover gives them a subtle surface change.

### Compatibility Preview

The signature preview sits below a divider in the assignment panel. It explains which real devices match the current task specification. The implementation clears old candidates, debounces checks (350ms), ignores superseded responses and verifies the candidate specification key before showing results. Its polite live region exposes busy state. Loading, failure with retry, no-match/empty and candidate states remain explicit. When preview retrieval fails, the UI explains that submission may continue and the scheduler checks actual conditions again. These behavior descriptions come from the current component source; the static sidecar snippet illustrates the failure/retry presentation only.

### Script and Execution Regions

The editor uses a near-white surface and monospace content. Execution output uses the dark console palette, wrapping logs with internal scrolling. Script previews preserve code whitespace and scroll horizontally. These regions establish content identity through type and tone rather than ornamental chrome. Loading icons rotate on a linear cycle (0.9s); the reduced-motion media query disables animation and transitions throughout the interface.

## Do's and Don'ts

### Do:

- Do use the frontmatter primitives for the built palette, typography and corner roles; retain the CSS custom properties as the implementation source.
- Do preserve visible keyboard focus and expose selected navigation with aria-current="page" and filter or view buttons with aria-pressed.
- Do show compatibility loading, failure and retry states for the current task specification, with the scheduler-validation explanation when the preview fails.
- Do reflow the headline and creation action at narrow widths and let the editor and assignment panel form one column.
- Do pair execution status with text and retain real script, log and result content as the interface evidence.

### Don't:

- Don't present the working direction, synthesized tonal ramps or the scoped finish verdict as a user-approved brand or whole-surface approval.
- Don't display compatibility candidates belonging to an earlier specification.
- Don't apply a panel shadow or a new decorative heading treatment as a default extension of this system.
- Don't imply an active native iPad executor or automatic architecture translation through controls; preserve their roadmap status.
