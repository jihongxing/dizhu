import { defineStore } from "pinia";
import type {
  ArrivalCheckResponse,
  ConsensusSummaryResponse
} from "@/entities/place/types";
import type { ProfileSummaryResponse } from "@/entities/profile/types";

type ArrivalContext = ArrivalCheckResponse & {
  acquired_at: string;
};

type ConsensusSummaryMap = Record<string, ConsensusSummaryResponse | undefined>;

function isArrivalContextActive(context?: ArrivalContext) {
  if (!context) {
    return false;
  }

  const expiresAt =
    new Date(context.acquired_at).getTime() + context.expires_in_seconds * 1000;

  return Number.isFinite(expiresAt) && expiresAt > Date.now();
}

export const useSessionStore = defineStore("session", {
  state: () => ({
    profile: null as ProfileSummaryResponse | null,
    arrivalContexts: {} as Record<string, ArrivalContext | undefined>,
    consensusByPlace: {} as ConsensusSummaryMap
  }),
  getters: {
    hasProfile: (state) => Boolean(state.profile)
  },
  actions: {
    setProfile(profile: ProfileSummaryResponse) {
      this.profile = profile;
    },
    setArrivalContext(placeId: string, payload: ArrivalCheckResponse) {
      this.arrivalContexts[placeId] = {
        ...payload,
        acquired_at: new Date().toISOString()
      };
    },
    clearArrivalContext(placeId: string) {
      delete this.arrivalContexts[placeId];
    },
    getArrivalContext(placeId: string) {
      const context = this.arrivalContexts[placeId];

      if (!isArrivalContextActive(context)) {
        if (context) {
          delete this.arrivalContexts[placeId];
        }
        return null;
      }

      return context;
    },
    setConsensusSummary(placeId: string, summary: ConsensusSummaryResponse) {
      this.consensusByPlace[placeId] = summary;
    }
  }
});
