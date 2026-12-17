# Offline worker render

## Check the binding

The worker needs ManimGL 1.7.2, the cube extension, PyAV, `wgpu`, a Vulkan driver, Xvfb, TeX, `dvisvgm`, FFmpeg and ffprobe. Use a verified host adapter for `manim-render`. Require a serialization lock for the TeX cache and one fresh writable render directory. Stop on a missing binding, a busy shared cache or an unsupported host.

The adapter receives `--no-upload` and `--no-sync` as fixed arguments. It must accept only reviewed scene files, a valid scene class and a workspace output directory. The underlying `render-and-sync.sh` understands `--no-sync`. The adapter consumes `--no-upload` and must **always** pass `--no-sync` to that script, including for high resolution. Never use the script's default delivery behavior. Disable network access for the entire render.

## Render a preview

Save this local test as `preview.py`. It moves a point along a short path.

```python
from manimlib import Dot, InteractiveScene, LEFT, RIGHT, TEAL_C, linear


class Preview(InteractiveScene):
    def construct(self):
        dot = Dot(LEFT, color=TEAL_C)
        self.add(dot)
        self.play(dot.animate.shift(2 * RIGHT), rate_func=linear, run_time=1)
        self.wait(0.25)
```

With the private adapter and policy in place, select a new local output directory.

```sh
catalog run manimgl-3b1b render --profile worker -- preview.py --scene Preview --low --out preview-out
ffprobe -v error -select_streams v:0 -count_frames -show_entries stream=width,height,nb_read_frames,codec_name:format=duration,size -of json preview-out/Preview.mp4
```

Require a video stream, positive width, height, duration, frame count and file size. Confirm that sync was skipped and there is no remote output. Check the beginning, middle and end for the expected motion. A valid container alone cannot prove that the scene changed.

## Diagnose a failed render

- Use batch mode `-w` under Xvfb. Interactive flags can wait for input indefinitely. On a CPU worker, check Mesa Lavapipe and the Vulkan loader.
- Verify `av` and the local TeX packages used by the scene, including `dsfont`, `tipa` and `physics`. Check installed fonts before relying on glyph widths.
- A TeX error can leave stale geometry. Stop other renders before retrying and use a clean per-job cache. Never clear another job's cache.
- For a blank background, add a full-frame rectangle behind the geometry or use `apply_theme` before adding scene elements. Check that labels remain legible in a decoded video frame.
