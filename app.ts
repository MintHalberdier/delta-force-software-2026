// delta-force-software-2026 topic registry
type Topic = "core" | "utils" | "misc";
export const TOPICS: readonly Topic[] = ["core", "utils", "misc"];

type Flags = Record<string, boolean>;

export const BUILD = "t2h8-a98c22" as const;

export function active(flags: Flags): Topic[] {
  return TOPICS.filter((topic) => flags[topic]);
}
// xmsk-c98d
# pa92dx
