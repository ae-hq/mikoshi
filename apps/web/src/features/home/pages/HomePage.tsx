import { AgentCrowd } from "@mikoshi/ui";

import { AskExample } from "../components/AskExample";
import { Footer } from "../components/Footer";
import { Hero } from "../components/Hero";
import { Setup } from "../components/Setup";
import { Story } from "../components/Story";
import { TopBar } from "../components/TopBar";

export function HomePage() {
  return (
    <>
      <AgentCrowd className="flex min-h-dvh flex-col">
        <TopBar />
        <Hero />
      </AgentCrowd>
      <Story />
      <AskExample />
      <Setup />
      <Footer />
    </>
  );
}
