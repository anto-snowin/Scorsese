"use client";

import { useMemo, useRef, useState } from "react";
import { Canvas } from "@react-three/fiber";
import { OrbitControls, Instances, Instance } from "@react-three/drei";
import * as THREE from "three";
import type { RenderSeat, Target, Obstacle } from "@/lib/seatmap";

const GOLD = "#C9A24B";

function seatColor(
  seat: RenderSeat,
  selected: boolean,
  highlightSection: string | null,
): string {
  if (selected) return "#F0D27A";
  if (seat.status === "booked" || seat.status === "held") return "#3a3b40";
  if (seat.status === "blocked") return "#5a2a26";
  if (highlightSection && seat.section_id !== highlightSection) return "#44464d";
  return seat.section_color || GOLD;
}

function Seats({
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
  const [hovered, setHovered] = useState<string | null>(null);

  return (
    <Instances limit={seats.length} castShadow receiveShadow>
      {/* A simple seat: a small box. One geometry, one draw call. */}
      <boxGeometry args={[0.55, 0.5, 0.55]} />
      <meshStandardMaterial roughness={0.6} metalness={0.1} />
      {seats.map((seat) => {
        const isSel = seat.id === selectedId;
        const color = seatColor(seat, isSel, highlightSection);
        return (
          <Instance
            key={seat.id}
            position={[seat.x, seat.y + 0.25, seat.z]}
            rotation={[0, seat.yaw, 0]}
            scale={seat.id === hovered ? 1.25 : 1}
            color={color}
            onClick={(e) => {
              e.stopPropagation();
              onSelect(seat);
            }}
            onPointerOver={(e) => {
              e.stopPropagation();
              setHovered(seat.id);
              document.body.style.cursor = "pointer";
            }}
            onPointerOut={() => {
              setHovered(null);
              document.body.style.cursor = "auto";
            }}
          />
        );
      })}
    </Instances>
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

function ObstacleBox({ o }: { o: Obstacle }) {
  const w = o.max_x - o.min_x;
  const h = o.max_y - o.min_y;
  const d = o.max_z - o.min_z;
  return (
    <mesh
      position={[o.min_x + w / 2, o.min_y + h / 2, o.min_z + d / 2]}
      castShadow
    >
      <boxGeometry args={[w, h, d]} />
      <meshStandardMaterial color="#2a2c34" roughness={0.9} />
    </mesh>
  );
}

export default function CinemaCanvas({
  seats,
  targets,
  obstacles,
  selectedId,
  highlightSection,
  onSelect,
}: {
  seats: RenderSeat[];
  targets: Target[];
  obstacles: Obstacle[];
  selectedId: string | null;
  highlightSection: string | null;
  onSelect: (seat: RenderSeat) => void;
}) {
  // Camera framing derived from seat spread.
  const center = useMemo(() => {
    if (seats.length === 0) return new THREE.Vector3(0, 2, 8);
    const avg = seats.reduce(
      (acc, s) => {
        acc.x += s.x;
        acc.y += s.y;
        acc.z += s.z;
        return acc;
      },
      { x: 0, y: 0, z: 0 },
    );
    return new THREE.Vector3(
      avg.x / seats.length,
      avg.y / seats.length + 2,
      avg.z / seats.length,
    );
  }, [seats]);

  const screen = targets.find((t) => t.kind === "screen" || t.kind === "stage");

  return (
    <Canvas
      shadows
      dpr={[1, 2]}
      camera={{ position: [0, 14, 34], fov: 45 }}
      style={{ background: "#0e0f13" }}
    >
      <ambientLight intensity={0.5} />
      <directionalLight
        position={[10, 20, 10]}
        intensity={0.8}
        castShadow
        shadow-mapSize={[1024, 1024]}
      />
      {/* Floor */}
      <mesh
        rotation={[-Math.PI / 2, 0, 0]}
        position={[0, -0.2, 10]}
        receiveShadow
      >
        <planeGeometry args={[60, 60]} />
        <meshStandardMaterial color="#15161a" roughness={1} />
      </mesh>

      {screen && <Screen target={screen} />}
      {obstacles.map((o) => (
        <ObstacleBox key={o.id} o={o} />
      ))}

      <Seats
        seats={seats}
        selectedId={selectedId}
        highlightSection={highlightSection}
        onSelect={onSelect}
      />

      <OrbitControls
        target={[center.x, center.y, center.z]}
        enablePan
        maxPolarAngle={Math.PI / 2.1}
        minDistance={5}
        maxDistance={70}
      />
    </Canvas>
  );
}
