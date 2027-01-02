import type { VersePart } from "./chapter";
import type { Link } from "./entry";

// What a claim's page shows, from internal/pages/claim.go.
export interface Claim {
  name: string;
  other_names: string[];
  // Such as "City of God 16.4, Augustine of Hippo"
  work: string;
  // The work's, such as "tradition/christian"
  tags: string[];
  verses: Link[];
  // In our words, not the work's
  explanation: string;
  passage: VersePart[];
  // The work's
  wikidata?: string;
  // On other sites
  described_at: Link[];
  sources: Link[];
}
