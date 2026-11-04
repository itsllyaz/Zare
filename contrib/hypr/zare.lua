-- Zare integration for Hyprland 0.57+ (Lua configuration).
-- Add `require("zare")` to ~/.config/hypr/hyprland.lua,
-- or paste these lines into your configuration.

hl.bind("SUPER + C", hl.dsp.exec_cmd("zare gui"))

-- Keep the popup floating, centered, and undecorated.
hl.window_rule({
  match = { class = "zare" },
  float = true,
  size = { 390, 580 },
  center = true,
})
