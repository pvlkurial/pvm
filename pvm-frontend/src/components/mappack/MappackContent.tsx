"use client";
import { useState } from "react";
import { Mappack, MappackTrack } from "@/types/mappack.types";
import { TracksByTier } from "@/utils/mappack.utils";
import { calculateCompletionStats } from "@/utils/player.utils";
import { useStoredState } from "@/hooks/useStoredState";
import { SearchInput } from "@/components/ui/search-input";
import { SwitchField } from "@/components/ui/switch";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { CompletionBar } from "@/components/common/CompletionBar";
import { LeaderboardTab } from "@/components/leaderboard/LeaderboardTab";
import { PlayerSearch } from "@/components/leaderboard/PlayerSearch";
import { PlayerDetailDialog } from "@/components/leaderboard/player-detail/PlayerDetailDialog";
import { TrackFilter } from "./TrackFilter";
import { TierSortButton, SortOrder } from "./TierSortButton";
import { InfoButton } from "./InfoButton";
import { TierSection } from "./TierSection";

export type MappackTab = "maps" | "leaderboard";

interface SelectedPlayer {
  playerId: string;
  playerName: string;
}

interface MappackContentProps {
  mappack: Mappack;
  sortedTiers: string[];
  tracksByTier: TracksByTier;
  onFilterChange: (tracks: MappackTrack[]) => void;
  mapSearch: string;
  onMapSearchChange: (query: string) => void;
  tierSortOrder: SortOrder;
  onTierSortOrderChange: (order: SortOrder) => void;
  selectedTab: MappackTab;
  onTabChange: (tab: MappackTab) => void;
  tierRefs: React.RefObject<{ [key: string]: HTMLDivElement | null }>;
  playerId?: string;
}

export function MappackContent({
  mappack,
  sortedTiers,
  tracksByTier,
  onFilterChange,
  mapSearch,
  onMapSearchChange,
  tierSortOrder,
  onTierSortOrderChange,
  selectedTab,
  onTabChange,
  tierRefs,
  playerId,
}: MappackContentProps) {
  const [alwaysShowTrackDetails, setAlwaysShowTrackDetails] = useStoredState(
    "alwaysShowTrackDetails",
    true,
    (raw) => raw === "true",
  );
  const [selectedPlayer, setSelectedPlayer] = useState<SelectedPlayer | null>(null);
  const selectPlayer = (playerId: string, playerName: string) =>
    setSelectedPlayer({ playerId, playerName });

  // Both panels stay mounted once shown and are just hidden when inactive, so
  // switching tabs keeps what they loaded: the leaderboard its players, the
  // maps tab its thumbnails (Nadeo serves those no-cache, so a remount would
  // request every one again).
  const [leaderboardOpened, setLeaderboardOpened] = useState(selectedTab === "leaderboard");
  if (selectedTab === "leaderboard" && !leaderboardOpened) {
    setLeaderboardOpened(true);
  }

  return (
    <div className="col-span-1 lg:col-span-4 lg:col-start-2">
      <div className="mb-4 flex items-center gap-2 pt-3">
        <TrackFilter
          timeGoals={mappack.timeGoals}
          tracks={mappack.MappackTrack}
          onFilterChange={onFilterChange}
        />
        <TierSortButton order={tierSortOrder} onChange={onTierSortOrderChange} />
        <InfoButton />
        <SwitchField
          label="Details"
          checked={alwaysShowTrackDetails}
          onCheckedChange={setAlwaysShowTrackDetails}
          className="ml-2"
        />
      </div>

      <Tabs
        value={selectedTab}
        onValueChange={(tab) => onTabChange(tab as MappackTab)}
      >
        <div className="mb-6 flex flex-wrap items-center gap-3">
          <TabsList>
            <TabsTrigger value="maps" className="h-9 px-5">
              Maps
            </TabsTrigger>
            <TabsTrigger value="leaderboard" className="h-9 px-5">
              Leaderboard
            </TabsTrigger>
          </TabsList>

          {/* The search follows the tab: it filters maps, or looks up a player. */}
          <div className="w-56">
            {selectedTab === "maps" ? (
              <SearchInput
                value={mapSearch}
                onChange={onMapSearchChange}
                onClear={() => onMapSearchChange("")}
                placeholder="Find a map..."
              />
            ) : (
              <PlayerSearch
                mappackId={mappack.id}
                onPlayerSelect={selectPlayer}
                placeholder="Find a player..."
              />
            )}
          </div>
        </div>

        <TabsContent value="maps" forceMount className="data-[state=inactive]:hidden">
          {playerId && (
            <div className="mb-8">
              <CompletionBar {...calculateCompletionStats(mappack.MappackTrack)} />
            </div>
          )}
          <div className="flex flex-col gap-8">
            {sortedTiers.map((tierName) => (
              <TierSection
                key={tierName}
                tierName={tierName}
                tierData={tracksByTier[tierName]}
                timeGoals={mappack.timeGoals}
                mappackId={mappack.id}
                alwaysShowDetails={alwaysShowTrackDetails}
                onRef={(el) => {
                  tierRefs.current[tierName] = el;
                }}
              />
            ))}
            {mapSearch.trim() && sortedTiers.length === 0 && (
              <p className="py-16 text-center font-display text-title text-faint">
                No maps found
              </p>
            )}
          </div>
        </TabsContent>

        <TabsContent
          value="leaderboard"
          forceMount
          className="data-[state=inactive]:hidden"
        >
          {leaderboardOpened && (
            <LeaderboardTab
              mappackId={mappack.id}
              mappackRanks={mappack.mappackRanks}
              onPlayerSelect={selectPlayer}
            />
          )}
        </TabsContent>
      </Tabs>

      {selectedPlayer && (
        <PlayerDetailDialog
          isOpen
          onClose={() => setSelectedPlayer(null)}
          playerId={selectedPlayer.playerId}
          playerName={selectedPlayer.playerName}
          mappackId={mappack.id}
          loggedInMappack={playerId ? mappack : undefined}
        />
      )}
    </div>
  );
}
