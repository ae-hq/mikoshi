import { AgentFigure, type AgentFigureProps } from "../AgentFigure/AgentFigure";

export type LoadingStateProps = Pick<AgentFigureProps, "agent" | "size"> & {
  /** Says what is loading, for everyone including screen reader users. */
  label: string;
};

export function LoadingState({ label, agent, size }: LoadingStateProps) {
  return (
    <div role="status" className="flex flex-col items-center gap-4 p-8">
      <AgentFigure agent={agent} size={size} motion="run" />
      <p className="text-sm text-muted-foreground">{label}</p>
    </div>
  );
}
