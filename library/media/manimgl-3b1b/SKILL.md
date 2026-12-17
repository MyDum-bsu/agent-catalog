---
name: manimgl-3b1b
description: Render a math animation with ManimGL on the worker and inspect the local video with ffprobe.
---

# Mathematical animation in ManimGL

Plan one insight per scene. Use ManimGL 1.7.2 with `manimlib` and the worker's `wgpu` renderer. Manim Community Edition has incompatible APIs. Read the [scene patterns](references/3b1b-patterns.md) when choosing transforms, trackers, axes or camera movement.

Render only reviewed scene code in the isolated worker environment. Require a private `manim-render` binding that serializes access to the TeX cache, disables network access and enforces local output. A missing binding stops rendering. Never dispatch to another machine or upload a clip.

## ManimGL and ManimCE API differences

| Wrong (ManimCE) | Correct (ManimGL 1.7.2) | Notes |
|---|---|---|
| `from manim import *` | `from manim_cube_ext import *` (or `from manimlib import *`) | `manim_cube_ext` re-exports `manimlib` + themes & helpers |
| `MathTex(r"...")` | `Tex(R"...", t2c={...})` | Use raw strings `R"..."`; `TexText(...)` for mixed prose + math |
| `Create(mob)` | `ShowCreation(mob)` | Reverse is `Uncreate(mob)` |
| `class S(ThreeDScene):` | `class S(InteractiveScene):` | Every `InteractiveScene` is natively 3D via `self.frame` |
| `self.camera.frame` / `move_camera` | `self.frame.animate.reorient(theta, phi, gamma, center, height)` | `reorient` takes **degrees**; 5th arg is **height**, not zoom |
| `self.camera.background_color = ...` | `apply_theme(self)` (`FullScreenRectangle` at `z_index=-1000`) | Mutating `camera.background_color` inside `construct()` has no effect in 1.7.2 `wgpu` |
| `CYAN` | `TEAL` / `TEAL_C` / `BLUE_B` | `CYAN` does **not** exist in `manimlib` |
| `TrueDot(0.08)` | `TrueDot(point, radius=0.08)` | First positional arg is `center`, **not** radius |
| `manim -pql file.py Scene` | Use the worker binding with `--low` and a scene name. | Keep the output in a new workspace directory. |

## Scene authoring workflow

1. **Plan beats before writing Python.** Split the animation into 3–6 crisp pedagogical beats (setup → intuition → algebraic/geometric reveal → motion sweep → settle). Keep at most 1–2 active visual ideas on screen per beat.
2. **Scaffold with `InteractiveScene` and `manim_cube_ext`.**
   - Call `apply_theme(self)` at the top of `construct()` (`3b1b`, `ink`, or `paper`; pass `gradient=True` for subtle native GPU depth).
   - Keep tunable constants at the top of the file or as class attributes, and extract reusable visual builders into `get_*` helper methods.
3. **Bind math to visuals.**
   - Color-match every mathematical symbol across `Tex(..., t2c=...)`, curves, vectors, and markers so the viewer's eye links algebra to geometry without reading captions.
   - Drive dynamic objects from `ValueTracker` + `always_redraw` / `f_always` / `bind_graph_to_func` rather than rebuilding duplicate static shapes.
   - Always pass `suspend_mobject_updating=True` when animating entry/exit (`FadeIn`, `ShowCreation`, `GrowFromCenter`) of `always_redraw` mobjects.
4. **Inspect a low-resolution render.** Verify movement, frame count, labels and mathematical correspondence before requesting a larger render. Follow the [worker procedure](references/cloud-cube-ops.md) for a local smoke test, output checks and cache safety.

## Visual checks

Every scene must pass these checks before promoting to `--hd`/`--uhd`:

- **Semantic color hierarchy:** Pick 1 primary (`BLUE_C`/`TEAL_C`), 1 highlight (`YELLOW`/`GOLD_C`), and at most 2 contrast roles (`RED_C`, `GREEN_C`, `PURPLE_C`). Keep axes, grids, and secondary context muted (`GREY_B`/`GREY_C`, low opacity). Never rainbow-color unrelated objects.
- **Zero unreadable overlaps:** Apply `.set_backstroke(backstroke_color(), 4)` to any `Tex` or `Text` sitting near curves, gridlines, or shaded areas. Pin HUD titles with `.fix_in_frame().set_z_index(2)`.
- **Named margins & safe bounds:** Use `SMALL_BUFF`, `MED_SMALL_BUFF`, `MED_LARGE_BUFF`, `LARGE_BUFF` with `to_edge`, `to_corner`, `next_to`, and `arrange`. Constrain wide equations with `.set_max_width(FRAME_WIDTH - 1.2)` so nothing clips the frame.
- **Purposeful choreography:**
  - Morph algebra with `TransformMatchingTex(..., key_map=..., matched_keys=...)` instead of blunt `FadeOut` + `FadeIn`.
  - Stagger groups with `LaggedStart(..., lag_ratio=0.1–0.2)` or `LaggedStartMap(...)`.
  - Use `rate_func=linear` for continuous parameter sweeps/orbits and `smooth` (default) for transitions; layer concurrent moves with `.set_anim_args(time_span=(t0, t1))`.
  - Insert breathing pauses (`self.wait(0.5)` to `self.wait(1.5)`) after every conceptual reveal.
- **3D depth & transparency hygiene:** For translucent 3D `ParametricSurface` bowls/shells in ManimGL 1.7.2 `wgpu`, call `.deactivate_depth_test()` on both the translucent surface and its `SurfaceMesh` (otherwise front-wall depth writes cut black holes out of the back wall during camera orbits!). Use `.apply_depth_test()` on 3D `VectorField`s, and pin screen HUDs with `.fix_in_frame().set_z_index(10)`.


## Details that affect the result

- Check a grid for equal horizontal and vertical unit lengths. Clip faded and major lines to the same bounds.
- Rebuild a failed TeX expression in a fresh private cache. A stale DVI can make a broken formula appear to work. Prefer `\lVert` and `\rVert` for norms in the worker template.
- Protect small labels with a narrow backstroke or a local background mask. Keep text upright through geometric transforms. Inspect the first and last frame of each transition.
- Keep static axes visible at frame zero. In a presentation, save the time of each settled beat. Let the viewer advance from a stable frame.
