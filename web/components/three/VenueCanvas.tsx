"use client";

import { useEffect, useLayoutEffect, useMemo, useRef } from "react";
import { Canvas, useThree } from "@react-three/fiber";
import { OrbitControls } from "@react-three/drei";
import * as THREE from "three";
import type { RenderSeat, Target, Obstacle } from "@/lib/seatmap";

export type Preview = { eye: [number, number, number]; target: [number, number, number] };

type OrbitRef = { target: THREE.Vector3; update: () => void };

// First-person controls: place the camera at the seat eye point looking at the
// target, then let the user drag to look around from there.
function PreviewControls({ preview }: { preview: Preview }) {
  const { camera } = useThree();
  const ref = useRef<OrbitRef>(null);
  useEffect(() => {
    camera.position.set(preview.eye[0], preview.eye[1], preview.eye[2]);
    if (ref.current) {
      ref.current.target.set(preview.target[0], preview.target[1], preview.target[2]);
      ref.current.update();
    }
  }, [camera, preview]);
  return (
    <OrbitControls
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      ref={ref as any}
      enablePan={false}
      enableZoom
      minDistance={0.3}
      maxDistance={400}
    />
  );
}

const GOLD = "#C9A24B";

function seatColor(
  seat: RenderSeat,
  selected: boolean,
  highlightSection: string | null,
): THREE.ColorRepresentation {
  if (selected) return "#F0D27A";
  if (seat.status === "booked" || seat.status === "held") return "#3a3b40";
  if (seat.status === "blocked") return "#5a2a26";
  if (highlightSection && seat.section_id !== highlightSection) return "#44464d";
  return seat.section_color || GOLD;
}

// Seats as a single InstancedMesh: one draw call for thousands of seats.
function SeatsInstanced({
  seats,
  selectedId,
  highlightSection,
  onSelect,
}: {
  seats: RenderSeat[];
  selectedId: string | null;
  highlightSection: string | null;
  onSelect: (seat: RenderSeat) => void;
}) {
  const ref = useRef<THREE.InstancedMesh>(null);
  const dummy = useMemo(() => new THREE.Object3D(), []);
  const color = useMemo(() => new THREE.Color(), []);

  // Positions are static: set matrices once per seat set.
  useLayoutEffect(() => {
    const mesh = ref.current;
    if (!mesh) return;
    seats.forEach((s, i) => {
      dummy.position.set(s.x, s.y + 0.25, s.z);
      dummy.rotation.set(0, s.yaw, 0);
      dummy.updateMatrix();
      mesh.setMatrixAt(i, dummy.matrix);
    });
    mesh.instanceMatrix.needsUpdate = true;
  }, [seats, dummy]);

  // Colors depend on selection/highlight/availability.
  useLayoutEffect(() => {
    const mesh = ref.current;
    if (!mesh) return;
    seats.forEach((s, i) => {
      color.set(seatColor(s, s.id === selectedId, highlightSection));
      mesh.setColorAt(i, color);
    });
    if (mesh.instanceColor) mesh.instanceColor.needsUpdate = true;
  }, [seats, selectedId, highlightSection, color]);

  return (
    <instancedMesh
      ref={ref}
      args={[undefined, undefined, Math.max(seats.length, 1)]}
      castShadow
      onClick={(e) => {
        e.stopPropagation();
        if (e.instanceId != null && seats[e.instanceId]) {
          onSelect(seats[e.instanceId]);
        }
      }}
      onPointerOver={() => {
        document.body.style.cursor = "pointer";
      }}
      onPointerOut={() => {
        document.body.style.cursor = "auto";
      }}
    >
      <boxGeometry args={[0.55, 0.5, 0.55]} />
      <meshStandardMaterial roughness={0.6} metalness={0.1} />
    </instancedMesh>
  );
}

function Screen({ target }: { target: Target }) {
  return (
    <mesh position={[target.x, target.y, target.z]}>
      <planeGeometry args={[target.width || 16, target.height || 7]} />
      <meshStandardMaterial
        color="#eef0ff"
        emissive="#8891c0"
        emissiveIntensity={0.6}
        side={THREE.DoubleSide}
      />
    </mesh>
  );
}

// Cricket/field ground: a green disc with a central pitch strip.
function Field({ target }: { target: Target }) {
  const radius = (target.width || 140) / 2;
  return (
    <group position={[target.x, 0, target.z]}>
      <mesh rotation={[-Math.PI / 2, 0, 0]} receiveShadow>
        <circleGeometry args={[radius, 64]} />
        <meshStandardMaterial color="#1f5d2e" roughness={1} />
      </mesh>
      <mesh rotation={[-Math.PI / 2, 0, 0]} position={[0, 0.02, 0]}>
        <planeGeometry args={[3, 20]} />
        <meshStandardMaterial color="#c9b98f" roughness={1} />
      </mesh>
    </group>
  );
}

function ObstacleBox({ o }: { o: Obstacle }) {
  const w = o.max_x - o.min_x;
  const h = o.max_y - o.min_y;
  const d = o.max_z - o.min_z;
  return (
    <mesh position={[o.min_x + w / 2, o.min_y + h / 2, o.min_z + d / 2]} castShadow>
      <boxGeometry args={[w, h, d]} />
      <meshStandardMaterial color="#2a2c34" roughness={0.9} />
    </mesh>
  );
}

// Compute a camera framing that fits the whole venue.
function useFrame(seats: RenderSeat[], targets: Target[]) {
  return useMemo(() => {
    const pts = seats.map((s) => [s.x, s.y, s.z] as const);
    for (const t of targets) pts.push([t.x, t.y, t.z]);
    if (pts.length === 0) {
      return {
        center: new THREE.Vector3(0, 2, 8),
        camPos: new THREE.Vector3(0, 14, 34),
        size: 20,
      };
    }
    const min = new THREE.Vector3(Infinity, Infinity, Infinity);
    const max = new THREE.Vector3(-Infinity, -Infinity, -Infinity);
    for (const [x, y, z] of pts) {
      min.min(new THREE.Vector3(x, y, z));
      max.max(new THREE.Vector3(x, y, z));
    }
    const center = min.clone().add(max).multiplyScalar(0.5);
    const size = Math.max(max.x - min.x, max.z - min.z, max.y - min.y, 8);
    const camPos = new THREE.Vector3(
      center.x,
      center.y + size * 0.75,
      center.z + size * 1.15,
    );
    return { center, camPos, size };
  }, [seats, targets]);
}

export default function VenueCanvas({
  seats,
  targets,
  obstacles,
  selectedId,
  highlightSection,
  onSelect,
  preview,
}: {
  seats: RenderSeat[];
  targets: Target[];
  obstacles: Obstacle[];
  selectedId: string | null;
  highlightSection: string | null;
  onSelect: (seat: RenderSeat) => void;
  preview?: Preview | null;
}) {
  const { center, camPos, size } = useFrame(seats, targets);
  const screen = targets.find((t) => t.kind === "screen" || t.kind === "stage");
  const field = targets.find((t) => t.kind === "pitch" || t.kind === "goal");

  return (
    <Canvas
      shadows
      dpr={[1, 2]}
      camera={{ position: [camPos.x, camPos.y, camPos.z], fov: 45, far: size * 6 }}
      style={{ background: "#0e0f13" }}
    >
      <ambientLight intensity={0.55} />
      <directionalLight
        position={[size, size * 1.5, size]}
        intensity={0.8}
        castShadow
      />
      {!field && (
        <mesh rotation={[-Math.PI / 2, 0, 0]} position={[center.x, -0.2, center.z]} receiveShadow>
          <planeGeometry args={[size * 2, size * 2]} />
          <meshStandardMaterial color="#15161a" roughness={1} />
        </mesh>
      )}
      {screen && <Screen target={screen} />}
      {field && <Field target={field} />}
      {obstacles.map((o) => (
        <ObstacleBox key={o.id} o={o} />
      ))}

      <SeatsInstanced
        seats={seats}
        selectedId={selectedId}
        highlightSection={highlightSection}
        onSelect={onSelect}
      />

      {preview ? (
        <PreviewControls preview={preview} />
      ) : (
        <OrbitControls
          target={[center.x, center.y, center.z]}
          enablePan
          maxPolarAngle={Math.PI / 2.05}
          minDistance={size * 0.15}
          maxDistance={size * 3}
        />
      )}
    </Canvas>
  );
}
