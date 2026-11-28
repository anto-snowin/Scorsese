# 3D Visualization Engine — Scorsese

## 1. Goal
Render venues in 3D and let a customer preview the **simulated** view from a specific seat, with explainable quality scoring and honest accuracy labeling.

## 2. Pipeline
```mermaid
flowchart LR
  BL["Blender<br/>author venue"] --> EXP["Export glTF/GLB<br/>+ Draco/Meshopt"]
  EXP --> OBJ[("Object storage")]
  OBJ --> CDN["CDN"]
  CDN --> R3F["React Three Fiber scene"]
  DB[("DB seat coords<br/>targets, obstacles")] --> R3F
  R3F --> SEL["Raycaster selection"]
  R3F --> FP["First-person seat camera"]
  FP --> VIS["Visibility / obstruction<br/>(raycast to targets)"]
  VIS --> SCORE["Deterministic seat score"]
```

## 3. Three viewing modes
1. **Venue Overview** — orbit the whole venue; section highlighting; availability heat.
2. **Interactive Seat Explorer** — zoom into a section, select individual seats, metadata panel (price, availability, score).
3. **First-Person Seat Preview** — camera placed at seat eye-height + orientation, looking toward the relevant target (screen/stage/pitch).

Controls: rotate, zoom, pan; select seat; highlight section; show availability + pricing.

## 4. Coordinate system
Right-handed metric (metres), Y-up. **DB coordinates and GLB model share one frame.** Each seat: `(x,y,z)`, `yaw`, `pitch`, `eye_height`. Targets and obstacles stored in the same frame. A deterministic transform maps DB → scene with zero fudge factors; any mismatch is a calibration bug, not a render tweak.

## 5. Visibility & obstruction
- **Line of sight:** cast a ray from seat eye-point to the target point(s). If it intersects a `venue_obstacle` bounding volume before reaching the target → obstruction detected (store label).
- **Viewing angle:** angle between seat forward vector and seat→target vector; penalize extreme angles.
- **Distance suitability:** too close / ideal / too far bands per venue type (cinema vs stadium differ).
- **Elevation suitability:** vertical angle to target; tiered seating vs flat floor.
- **Overall score:** weighted, deterministic combination (weights per venue type, `algo_version` recorded). Explanation lists each component's contribution. **Not ML** — we will not claim an ML model.

## 6. Accuracy / honesty
Every preview shows `geometry_tier` (`approximate | calibrated | verified`). We **never** present an approximate view as a verified real-world photo. Metadata travels with the view response.

## 7. Performance
- **GLB compression** (Draco/Meshopt), lazy-load engine via `dynamic()`.
- **InstancedMesh** for seats (thousands of seats = one draw call, not thousands of meshes).
- **LOD** (overview vs. section detail), **frustum culling**, section-level loading.
- **Reusable materials**, efficient raycasting (section-scoped), texture optimization.
- **Fallback:** device-capability detection → 2D seat map + still-image/precomputed preview for low-end devices. Mobile/tablet/desktop all supported.
- Measure real FPS/draw-calls/memory; don't claim optimization without evidence (perf tests in [TESTING_STRATEGY](TESTING_STRATEGY.md)).

## 8. Test hooks
Pure functions for coordinate transforms, camera positioning, angle/distance/visibility math — unit-tested with known geometric fixtures (e.g., a seat behind a pillar MUST report obstruction). See [TESTING_STRATEGY](TESTING_STRATEGY.md) §3D.

## 9. Asset authoring notes
- Cinema (Phase 4): raked floor, screen target, a few test pillars for obstruction fixtures.
- Cricket stadium (Phase 5): tiered bowl, field centroid target, simplified stands.
- Keep polycounts modest; detail via normal maps, not geometry.
