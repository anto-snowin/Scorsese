import { EventDetailClient } from "@/components/views/EventDetailClient";

// Uses the runtime route param; render at request time rather than prerender.
export const instant = false;

export default async function EventDetailPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  return <EventDetailClient id={id} />;
}
