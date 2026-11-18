# Tasks

## 1. Copy Logo
- [x] Copy `logo.png` from root to `web/public/logo.png` so it is served by the frontend.
- [x] Copy `logo.png` to `web/src/assets/logo.png` (optional, but good for Vite import/reference).

## 2. Update README
- [x] Reference `logo.png` at the top of the root `README.md` using clean Markdown formatting.

## 3. Implement Dark Theme (Nord color palette)
- [x] Define the Nord dark theme CSS variables in `web/src/styles/theme.css`.
- [x] Override minimal hover background and other necessary rules for the dark theme.
- [x] Add a theme selector / toggle in `web/src/App.tsx` (e.g. in the Navbar next to the refresh button).
- [x] Use `localStorage` to persist the user's theme preference.

## 4. Implement About Option in UI
- [x] Add an "About" button in the Navbar.
- [x] Create an "About" dialog using `@blueprintjs/core` `<Dialog>` component.
- [x] Show the logo (`logo.png`), versioning, and credits (copyright Mattia Moretti, technologies used, license details).

## 5. Verification
- [x] Compile frontend: run build scripts to ensure no TS or linting issues.
- [x] Verify light and dark theme appearance.
- [x] Verify the About dialog is correctly styled.

---

## Results & Review

### Files Modified:
1. `README.md` (root): Added the logo at the top using `<img src="logo.png" />`.
2. `web/src/styles/theme.css`: Added Nord Dark Theme class `.theme-dark-nord` overriding CSS variables:
   - Primary Background: Nord Polar Night 0 (`#2e3440`)
   - Secondary Background: Nord Polar Night 1 (`#3b4252`)
   - Tertiary Background: Nord Polar Night 2 (`#434c5e`)
   - Text Colors: Nord Snow Storm (`#eceff4`, `#e5e9f0`, `#d8dee9`)
   - Primary Accent: Nord Frost 8 (`#88c0d0`)
   - Minimal button hover state adjustments and border styling for menus/popovers in dark mode.
3. `web/src/App.tsx`:
   - Imported the logo.
   - Added states for theme (`editorial` vs `dark-nord`) and About Dialog open state.
   - Handled body class addition (`theme-dark-nord`) and theme persistence in local storage.
   - Modified Navbar with "About" and "Light Theme / Dark Theme" toggle buttons.
   - Rendered BlueprintJS `<Dialog>` showing:
     - Centered Parq logo.
     - Version `1.0.0`.
     - Product description.
     - Credits (Mattia Moretti, technology stack details, MIT license notice).

### Files Created:
1. `web/public/logo.png` & `web/src/assets/logo.png`: Copied from `logo.png` in root.

### Build Verification:
- Ran `npm run build` inside `web/` successfully. The Vite production bundle built without any compilation/TypeScript errors.
- Checked backend compilation: `go build -ldflags="-s -w" -o parq .` successfully compiled without error.
