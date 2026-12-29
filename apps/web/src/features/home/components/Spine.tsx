type SpineProps = {
  title: string;
  notes: string[];
};

/** The side of the page, laid out like the folded card of a cassette. Decorative. */
export function Spine({ title, notes }: SpineProps) {
  return (
    <div
      aria-hidden="true"
      data-quiet=""
      className="flex shrink-0 uppercase select-none max-sm:flex-col sm:sticky sm:top-0 sm:h-dvh"
    >
      <div className="border-2 border-foreground p-2 text-sm max-sm:mx-4 max-sm:mt-4 sm:my-4 sm:border-l-0 sm:py-4">
        <div className="flex h-full justify-between gap-6 sm:writing-vertical">
          {notes.map((note) => (
            <span key={note}>{note}</span>
          ))}
        </div>
      </div>
      <div className="border-dashed border-border px-4 max-sm:pt-5 sm:ml-4 sm:border-x-2 sm:px-6 sm:py-4">
        <p className="text-spine-wide sm:text-spine sm:writing-vertical">{title}</p>
      </div>
    </div>
  );
}
