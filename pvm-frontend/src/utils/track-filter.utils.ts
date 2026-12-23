import { MappackTrack } from "@/types/mappack.types";
import { stripFormatting } from "./text.utils";

/** An author whose name is not known yet is given by account id. */
const ACCOUNT_ID = /^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$/i;

/** Drops case, accents and spaces: map names are often written "l i k e  t h i s". */
function normalize(text: string): string {
  return text
    .normalize("NFKD")
    .replace(/[\u0300-\u036f\s]/g, "")
    .toLowerCase();
}

/** Tracks whose name or author contains the query. */
export function searchTracks(tracks: MappackTrack[], query: string): MappackTrack[] {
  const needle = normalize(query);
  if (!needle) return tracks;

  return tracks.filter(({ track }) => {
    const author = ACCOUNT_ID.test(track.author) ? "" : track.author;
    return [stripFormatting(track.name), author].some((text) =>
      normalize(text).includes(needle),
    );
  });
}

/** Tracks on which the given time goal has not been achieved yet. */
export function filterTracksByTimeGoal(
  tracks: MappackTrack[],
  timeGoalId: number | null,
): MappackTrack[] {
  if (timeGoalId === null) {
    return tracks;
  }

  return tracks.filter((track) => {
    const timeGoalStatus = track.timeGoalMappackTrack?.find(
      (tg) => tg.time_goal_id === timeGoalId,
    );
    return timeGoalStatus?.is_achieved !== true;
  });
}

export function getNotAchievedCount(
  tracks: MappackTrack[],
  timeGoalId: number,
): number {
  return filterTracksByTimeGoal(tracks, timeGoalId).length;
}
