import { expect, test } from "vitest";

import { initials } from "./initials";

test.each([
  ["alice", "A"],
  ["Ada Lovelace", "AL"],
  ["Ada King Lovelace", "AL"],
  ["jean-pierre", "JP"],
  ["Ada O'Brien", "AO"],
  ["  (ada)   lovelace  ", "AL"],
  ["ʻAulani Kaʻiulani", "AK"],
  ["Ka‘iulani", "K"],
  ["e\u0301lodie", "É"],
  ["山田 太郎", "山太"],
  ["𝒜da", "𝒜"],
  ["", ""],
  ["🙂", ""],
])("%s gives %s", (name, expected) => {
  expect(initials(name)).toBe(expected);
});
