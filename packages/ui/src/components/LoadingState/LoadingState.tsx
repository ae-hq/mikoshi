import { Orbs, type OrbsProps } from "../Orbs/Orbs";

export type LoadingStateProps = Pick<OrbsProps, "size"> & {
  /** Says what is loading, for everyone including screen reader users. */
  label: string;
};

export function LoadingState({ label, size }: LoadingStateProps) {
  return (
    <div role="status" className="flex flex-col items-center gap-5 p-8">
      <Orbs size={size} motion="orbit" />
      <p className="text-sm text-muted-foreground">{label}</p>
    </div>
  );
}
