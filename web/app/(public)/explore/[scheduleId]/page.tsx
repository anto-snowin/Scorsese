import { ExploreClient } from "@/components/views/ExploreClient";

// Uses the runtime route param; render at request time rather than prerender.
export const instant = false;

export default async function ExplorePage({
  params,
}: {
  params: Promise<{ scheduleId: string }>;
}) {
  const { scheduleId } = await params;
  return <ExploreClient scheduleId={scheduleId} />;
}
