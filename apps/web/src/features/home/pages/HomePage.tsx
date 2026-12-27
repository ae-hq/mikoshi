import { AgentCrowd } from "@mikoshi/ui";

import { Cover } from "../components/Cover";
import { Intro } from "../components/Intro";
import { Scatter } from "../components/Scatter";
import { Spine } from "../components/Spine";

const NOTES = ["Mikoshi", "01", "Early development"];

const LINES = [
  "MI",
  "M   I              KOSH",
  "MIKO",
  "MIKOSH",
  "MIKOS          HI        MI                                                    KO                                                                      S  H  I",
  "MIKO         S                                    HIMIKO",
  "MIK      O            S                               HI                                                                                        M      IK     OSHI",
  "MI            K         OSHI",
  "MIKOSH      I                                                                                                                        M",
  "MIKOSHI  MI",
  "MIK        O                    SHI                  M      IK O                                        SHI                                              MIKOSHIMI",
  "MIKOSHI",
  "M                                                                                                I",
  "MIKOSH    I     M     I     K     O                                                                          S     H     IMIKOSHI",
];

export function HomePage() {
  return (
    <AgentCrowd className="flex min-h-dvh max-sm:flex-col">
      <Spine title="Mikoshi" notes={NOTES} />
      <Cover>
        <Scatter lines={LINES} />
        <Intro />
      </Cover>
    </AgentCrowd>
  );
}
