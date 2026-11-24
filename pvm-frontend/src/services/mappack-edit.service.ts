import { Mappack } from "@/types/mappack.types";
import { authenticatedRequest } from "./api";
import { DEFAULT_MAPPACK_TYPE } from "@/constants/mappack-types";

export const mappackEditService = {
  updateMappack: async (mappack: Mappack): Promise<void> => {
    const payload = {
      id: mappack.id,
      name: mappack.name,
      description: mappack.description,
      thumbnailURL: mappack.thumbnailURL,
      isActive: mappack.isActive,
      type: mappack.type || DEFAULT_MAPPACK_TYPE,
      featured: mappack.featured ?? false,
      isNew: mappack.isNew ?? false,
      mapStyleName: mappack.mapStyleName,
      organization: mappack.organization,
      accentColor: mappack.accentColor,
      sheeturl: mappack.sheeturl,
      discordurl: mappack.discordurl,
      websiteurl: mappack.websiteurl,
      timeGoals: mappack.timeGoals.map((tg) => ({
        id: tg.id,
        name: tg.name,
        mappack_id: mappack.id,
        multiplier: tg.multiplier,
      })),
      mappackTiers: mappack.mappackTiers.map((tier) => ({
        id: tier.id,
        name: tier.name,
        mappack_id: mappack.id,
        points: tier.points,
        color: tier.color,
        orderPosition: tier.orderPosition ?? 0,
        // Sent back verbatim: the mappack save writes every tier column, so
        // omitting these would reset hidden tiers and their thresholds.
        is_hidden: tier.is_hidden ?? false,
        threshold: tier.threshold ?? 0,
      })),
      mappackRanks: mappack.mappackRanks.map((rank) => ({
        id: rank.id,
        name: rank.name,
        mappack_id: mappack.id,
        pointsNeeded: rank.pointsNeeded,
        color: rank.color,
        backgroundGlow: rank.backgroundGlow,
        invertedColor: rank.invertedColor,
        textShadow: rank.textShadow,
        glowIntensity: rank.glowIntensity,
        borderWidth: rank.borderWidth,
        borderColor: rank.borderColor,
        symbolsAround: rank.symbolsAround,
        animationType: rank.animationType,
        cardStyle: rank.cardStyle,
        backgroundPattern: rank.backgroundPattern,
        fontSize: rank.fontSize,
        fontWeight: rank.fontWeight,
      })),
      MappackTrack: mappack.MappackTrack.map((track) => ({
        mappack_id: track.mappack_id,
        track_id: track.track_id,
        tier_id: track.tier_id,
        mapStyle: track.mapStyle,
        orderPosition: track.orderPosition,
        timeGoalMappackTrack: track.timeGoalMappackTrack.map((tg) => ({
          track_id: track.track_id,
          mappack_id: mappack.id,
          time_goal_id: tg.time_goal_id,
          time: tg.time,
        })),
      })),
    };

    await authenticatedRequest(`/mappacks/${mappack.id}`, "PUT", payload);
  },

  deleteTimeGoal: async (
    mappackId: string,
    timeGoalId: number,
  ): Promise<void> => {
    await authenticatedRequest(`/mappacks/${mappackId}/timegoals/${timeGoalId}`, "DELETE");
  },

  deleteTier: async (mappackId: string, tierId: number): Promise<void> => {
    await authenticatedRequest(`/mappacks/${mappackId}/tiers/${tierId}`, "DELETE");
  },

  deleteRank: async (mappackId: string, rankId: number): Promise<void> => {
    await authenticatedRequest(`/mappacks/${mappackId}/ranks/${rankId}`, "DELETE");
  },

  deleteTrack: async (mappackId: string, trackId: string): Promise<void> => {
    await authenticatedRequest(`/mappacks/${mappackId}/tracks/${trackId}`, "DELETE");
  },
};
