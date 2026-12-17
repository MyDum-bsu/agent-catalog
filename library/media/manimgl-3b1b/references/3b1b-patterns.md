# 3b1b ManimGL Idioms & Patterns (v1.7.2 `wgpu`)

Distilled directly from Grant Sanderson's `_2025/` and `_2026/` scenes (`laplace`, `grover`, `hairy_ball`, `cross_entropy`) and `3b1b/manim` v1.7.2 (`wgpu` backend).

---

## 1. Scene Architecture & Interactive Workflow

### Standard Skeleton
```python
from manim_cube_ext import *


class DampedOscillator(InteractiveScene):
    # Put tuneable parameters as class attributes
    damping = 0.25
    omega = 2.0

    def construct(self):
        apply_theme(self, name="3b1b", gradient=True)
        axes = self.get_axes()
        # ... build via get_* helpers, organize by pedagogical beat ...

    def get_axes(self):
        axes = Axes((0, 8, 1), (-1.2, 1.2, 0.5), width=10.5, height=4.8)
        axes.shift(DOWN * 0.5)
        return axes
```

- Always inherit from `InteractiveScene` (it handles 2D and 3D identically via `self.frame`).
- Keep `construct()` readable as a sequence of story beats (`# Setup`, `# Algebraic reveal`, `# Parameter sweep`). Move complex mobject assembly into `get_*` methods or module-level pure functions.
- Group/VGroup cascades spatial transforms (`shift`, `scale`, `rotate`, `move_to`, `next_to`) and styling (`set_color`, `set_opacity`, `set_fill`, `set_stroke`, `fade`) recursively to all submobjects — never hand-loop simple style updates.

### Interactive / Presenter Flags (When Running Locally on a Workstation)
- `manimgl file.py Scene -e 42` — drop into IPython embed at line 42; iterate with `checkpoint_paste()`, `checkpoint_paste(skip=True)`, `checkpoint_paste(record=True)`.
- `manimgl file.py Scene -p` — presenter mode (pauses at every `self.wait()` until space/right-arrow, like a slide deck).
- In headless worker renders, always pass `-w` (never `-e` or `-p`).

---

## 2. `Tex`, `TransformMatchingTex`, and Live Numbers

### Semantic Coloring (`t2c`) & Part Selection
```python
colors = color_gradient([TEAL, RED], 3, interp_by_hsl=True)
eq = Tex(
    R"m x''(t) + \mu x'(t) + k x(t) = F_0 \cos(\omega t)",
    t2c={
        "x(t)": colors[0],
        "x'(t)": colors[1],
        "x''(t)": colors[2],
        R"\omega": PINK,
    },
    font_size=54,
)
eq.set_backstroke(backstroke_color(), 4)
```
- Use raw strings `R"..."` for all LaTeX.
- `manimlib`'s default template defines `\minus` for a compact unary minus (`e^{\minus st}`).
- Select submobjects by substring or compiled regex:
  ```python
  all_x = eq.get_parts_by_tex("x")
  ks = eq.get_parts_by_tex(re.compile(r"k_\{\d\}"))
  ```
- Isolate/dim parts cleanly via `MoveToTarget`:
  ```python
  pieces.generate_target()
  pieces.target.set_fill(opacity=0.35)
  pieces.target[3].set_fill(opacity=1.0)
  pieces.target.space_out_submobjects(1.2)
  self.play(MoveToTarget(pieces))
  ```

### Formula Morphing (`TransformMatchingTex`)
Signature:
```python
TransformMatchingTex(
    source, target,
    matched_keys=[],      # substrings forced to match across both formulas
    key_map={},           # {"old_substr": "new_substr"} explicit remap
    matched_pairs=[],     # [(src_submob, dst_submob), ...]
    match_animation=Transform,
    mismatch_animation=Transform,  # or FadeTransform
    run_time=2,
    lag_ratio=0,
    path_arc=0,
)
```
Pattern:
```python
self.play(
    TransformMatchingTex(
        eq1, eq2,
        key_map={R"\alpha": "0.25"},
        matched_keys=["x", R"\sin(2x)"],
        path_arc=30 * DEG,
    ),
    run_time=1.4,
)
```
- `TransformMatchingStrings` works identically on `Text(...)` and `Tex(...)`.
- `TransformFromCopy(src, dst)` animates a flying copy while leaving `src` intact.
- `FadeTransform(src, dst)` cross-fades shapes cleanly when glyph topology differs sharply.

### Live Changing Numbers Inside `Tex`
```python
integral = Tex(R"\int^{0.01}_0 1 \, dt = 0.01", font_size=64)
decimals = integral.make_number_changeable("0.01", replace_all=True, num_decimal_places=2)
for dec in decimals:
    dec.add_updater(lambda m: m.set_value(t_tracker.get_value()))
```
- For one-off numeric animation without a tracker: `self.play(ChangeDecimalToValue(dec, 5.0))`.
- Use `edge_to_fix=LEFT` in `DecimalNumber(...)` so expanding digits don't jitter left/right.

---

## 3. Updaters, `ValueTracker`, `always_redraw`, and `f_always`

### The Three Updater Patterns
1. **Stateful transform updater (`add_updater`):**
   ```python
   x_tracker = ValueTracker(0.0)
   get_x = x_tracker.get_value
   dot.add_updater(lambda m: m.move_to(axes.c2p(get_x(), f(get_x()))))
   ```
2. **Time-based updater (`lambda m, dt:`):**
   ```python
   t_tracker.add_updater(lambda m, dt: m.increment_value(v_tracker.get_value() * dt))
   ```
   In `manimgl 1.7.2`, time-based (`dt`) updaters step per simulated frame even during skipped animations (`-n` / `-s`).
3. **Method shorthand (`f_always` / `always`):**
   ```python
   # Passes callables evaluated every frame
   h_line.f_always.put_start_and_end_on(output_dot.get_center, shown_graph.get_end)
   ```
4. **Full regeneration (`always_redraw`):**
   ```python
   tangent = always_redraw(lambda: axes.get_tangent_line(get_x(), graph, length=4))
   ```

### Critical Updater Pitfalls
- **Entry/exit animations fight `always_redraw`:** Always pass `suspend_mobject_updating=True`:
  ```python
  self.play(FadeIn(tangent, suspend_mobject_updating=True))
  ```
- **`mob.become(...)` does NOT preserve `z_index`:** Re-apply `.set_z_index(...)` after `.become(...)` inside any updater.
- **Dynamic graphs:** Prefer `axes.bind_graph_to_func(graph, lambda t: np.exp(-get_s() * t))` or `shown_graph.add_updater(lambda m: m.pointwise_become_partial(graph, 0, frac()))` instead of recreating a `ParametricCurve` from scratch every frame.
- **Tracing paths:**
  ```python
  trail = TracedPath(dot.get_center, time_traced=3.0, stroke_color=YELLOW, stroke_width=2.5)
  ```

---

## 4. `CameraFrame` & 3D Cinematography

`frame = self.frame` controls both 2D pan/zoom and 3D perspective.

### `reorient` Signature & Units Gotcha
```python
frame.animate.reorient(
    theta_degrees=None,  # Azimuth around +z (DEGREES) — comes FIRST!
    phi_degrees=None,    # Polar tilt from +z: 0 = top-down, 90 = horizon (DEGREES)
    gamma_degrees=None,  # Camera roll (DEGREES)
    center=None,         # Look-at point (x, y, z)
    height=None,         # Visible frame height (NOT zoom; smaller = zoomed in, default FRAME_HEIGHT=8)
)
```
- **Units asymmetry:** `reorient(...)` takes **DEGREES**, whereas `frame.set_theta()`, `set_phi()`, `set_gamma()`, and `increment_*()` take **RADIANS** by default (pass `units=DEG` if needed).
- Leave any argument `None` to keep its current value; reset cleanly with `frame.animate.to_default_state()`.
- **Ambient orbit pattern:**
  ```python
  self.play(frame.animate.reorient(-28, 74, 0, OUT, 8.5), run_time=2)
  frame.clear_updaters()
  frame.add_ambient_rotation(rate=2 * DEG)  # deg/sec; call clear_updaters() before next move
  ```
- **Concurrent timed camera move (`time_span`):**
  ```python
  self.play(
      v_tracker.animate.set_value(12),
      frame.animate.reorient(0, 0, 0, (10, 2, 0), 14).set_anim_args(time_span=(3, 8)),
      run_time=10,
  )
  ```
- **Perspective control:** `frame.set_field_of_view(35 * DEG)` (telephoto ~`10*DEG`, default ~`45*DEG`, wide ~`75*DEG`).
- **HUD overlays:** Pin titles/legends with `hud.fix_in_frame().set_z_index(2)`.
- **Clip planes:** `surface.set_clip_plane(RIGHT, 0.0)` or animate `surface.animate.set_clip_plane(UP, 1.5)` for clean cross-section reveals.

### Z-Index Layering Convention
| `z_index` | Role |
|---|---|
| `-1000` | Theme full-screen backdrop (`apply_theme`) |
| `-1` | Shaded areas, subtle grids, background panels |
| `0` | Default geometry, axes, primary curves/surfaces |
| `1` | Highlight dots, vectors, focal paths |
| `2` | Pinned HUD titles, legends, key callouts |

---

## 5. Coordinate Systems, Curves, Glowing Markers & 3D Surfaces

### 2D `Axes` / `NumberPlane` / `ComplexPlane`
```python
axes = Axes(
    x_range=(-4, 4, 1),
    y_range=(-3, 3, 1),
    width=8.0,
    height=5.5,
    axis_config=dict(stroke_color=GREY_B, stroke_width=2),
)
axes.add_coordinate_labels(font_size=22, num_decimal_places=0)
graph = axes.get_graph(lambda x: 0.5 * x**2 - 1, x_range=(-3, 3, 0.02))
graph.set_stroke(TEAL_C, 3.5)
area = axes.get_area_under_graph(graph, x_range=(-1, 2), fill_color=BLUE_D, fill_opacity=0.45)
```
- `axes.c2p(x, y)` / `axes.p2c(pt)` convert between data coordinates and scene space.
- `axes.i2gp(x, graph)` evaluates the exact scene point on `graph` at data `x`.
- Grant's signature glowing point:
  ```python
  dot = Group(TrueDot(pt, radius=0.05), GlowDot(pt, radius=0.22, glow_factor=2.0)).set_color(YELLOW)
  # Or simply: glow_dot(pt, color=YELLOW) from manim_cube_ext
  ```

### 3D `ThreeDAxes`, `ParametricSurface`, `SurfaceMesh`
```python
axes = ThreeDAxes(x_range=(-3, 3, 1), y_range=(-3, 3, 1), z_range=(0, 4, 1))
surface = axes.get_graph(lambda x, y: 0.25 * (x**2 + 2 * y**2), resolution=(81, 81))
surface.set_color(BLUE_E, opacity=0.8)
surface.set_shading(0.25, 0.35, 0.3)
surface.set_sort_to_camera()  # Essential for clean transparency

mesh = SurfaceMesh(surface, resolution=(17, 17))
mesh.set_stroke(WHITE, width=1.0, opacity=0.22)
```
- Phase/domain coloring on surfaces: `surface.color_by_uv_function(lambda u, v: z_to_color(f(complex(u, v))))`.
- Smooth 3D trajectory curves: `curve = VMobject().set_points_smoothly(axes.c2p(xs, ys, zs))`.

---

## 6. Vector Fields & Streamlines (`manimgl` 1.7.2)

### `VectorField` (Vectorized NumPy Function!)
```python
def field_func(points):
    # points has shape (N, 3) in coordinate-system units; return (N, 3)
    x, y, z = points.T
    return np.column_stack((-y, x, np.zeros_like(z)))

field = VectorField(
    field_func,
    plane,
    density=1.5,
    stroke_width=2.5,
    max_vect_len_to_step_size=0.8,
    color_map_name="3b1b_colormap",
)
field.apply_depth_test()  # When used in 3D
```
- For time-dependent fields: `TimeVaryingVectorField(lambda pts, t: ..., plane)`.
- For flowing streamlines:
  ```python
  lines = StreamLines(
      lambda p: np.array([-p[1], p[0], 0.0]),  # single-point callback
      plane,
      density=1.2,
      solution_time=3,
      stroke_width=1.5,
      color_by_magnitude=True,
  )
  animated = AnimatedStreamLines(lines, lag_range=3, rate_multiple=1.0)
  self.add(animated)
  self.wait(4)
  ```
- On spheres (`_2026/hairy_ball/spheres.py` idiom): generate uniform seeds with `fibonacci_sphere(n)`, pass `sample_coords=1.01 * pts`, and project integrated streamline points back onto the unit sphere with `normalize_along_axis(pts, 1)`.

---

## 7. Choreography, Timing & Emphasis

### Staggering & Rate Functions
- `LaggedStart(*anims, lag_ratio=0.1)` — default `lag_ratio` is `0.05` (95% overlap).
- `LaggedStartMap(FadeIn, group, shift=UP * 0.2, lag_ratio=0.1, run_time=1.5)` — stagger one animation across submobjects.
- `anim.set_anim_args(time_span=(t0, t1), rate_func=...)` — place an animation cleanly inside a longer `self.play(..., run_time=T)`.
- Key `rate_func`s:
  - `smooth` (default) — organic S-curve for moves and reveals.
  - `linear` — constant speed for tracking dots, orbits, and progress sweeps.
  - `there_and_back` / `there_and_back_with_pause` — temporary emphasis pulses.
  - `rush_into` / `rush_from` — snap into impact or ease out of launch.
  - `bezier([0, 1, 1, 1])` — crisp fast-attack settle (title cards & slams).
  - `squish_rate_func(smooth, 0.2, 0.8)` — compress easing into a sub-window.

### Highlights & Annotations
- `FlashAround(mob, color=YELLOW, time_width=0.4, run_time=1.2)` — iconic 3b1b travelling outline highlight.
- `VShowPassingFlash(curve.copy().set_stroke(YELLOW, 6), time_width=0.35)` — pulse running along a path.
- `SurroundingRectangle(mob, buff=0.15, stroke_color=YELLOW, stroke_width=2)` — persistent callout box.
- `Brace(mob, DOWN)` + `brace.get_tex(R"...")` — clean mathematical grouping annotations.
- `mob.save_state()` → modify → `self.play(Restore(mob))` — zero-boilerplate rewind.

---

## 8. `wgpu` Renderer Notes (v1.7.2)

- **Native smooth gradients:** `rect.set_fill([bottom_color, top_color], 1.0, gradient_direction=UP)` renders per-fragment in `fill.wgsl` with zero banding.
- **Draw merging:** Unfilled strokes merge automatically; filled non-overlapping VGroups merge if marked appropriately. Avoid creating thousands of tiny separate `Text` objects in per-frame updaters (each rebuild uploads new GPU textures — guard with a value-changed check before calling `.become()`).
- **Direct data writes:** `mob.data` and `mob.uniforms` are `StructuredArray`s that count writes to know when to re-upload to GPU. Wrap slice mutations in `with mob.data.being_written() as data:` or call `mob.note_change()`.
