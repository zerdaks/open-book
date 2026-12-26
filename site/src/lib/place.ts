import type { Link, Mention } from "./entry";

// What a place's page shows, from internal/pages/place.go.
export interface Place {
  name: string;
  other_names: string[];
  types: string[];
  located_in?: Link;
  places_in: Link[];
  said_to_be_the_same_as: Link[];
  born_here: Link[];
  died_here: Link[];
  borders: Link[];
  // Latitude and longitude
  coordinate_location?: [number, number];
  coordinate_confidence?: number;
  certainty?: string;
  events: Link[];
  mentions: Mention[];
  sources: string[];
}
