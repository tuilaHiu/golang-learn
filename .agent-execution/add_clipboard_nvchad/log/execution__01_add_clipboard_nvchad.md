## [2025-12-16 17:25:40] Task: Enable NvChad clipboard provider on Wayland
- **Action:** Update
- **Files Affected:**
  - `/home/tuilahiu/.config/nvim/lua/options.lua`
- **Summary:** Added `unnamedplus` clipboard setting and explicit `wl-clipboard` provider so NvChad can use system clipboard under Wayland.
- **Verify:** Open Neovim and run `:checkhealth provider`; Clipboard section should report OK.
- **Status:** ✅ Success
