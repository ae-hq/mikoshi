import type { Meta, StoryObj } from "@storybook/react-vite";

import {
  AgentFigure,
  Badge,
  Button,
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
  EmptyState,
  ErrorState,
  Input,
  LoadingState,
} from "./index";

const meta = { parameters: { layout: "fullscreen" } } satisfies Meta;

export default meta;

/** Every component together, to judge the look as a whole. */
export const Overview: StoryObj = {
  render: () => (
    <div className="mx-auto grid max-w-5xl gap-4 p-4 lg:grid-cols-2">
      <Card variant="brand" size="lg" className="items-center lg:col-span-2">
        <EmptyState
          size="lg"
          media={
            <div className="flex">
              <AgentFigure agent="claude" size="lg" />
              <AgentFigure agent="codex" size="lg" />
              <AgentFigure agent="gemini" size="lg" />
            </div>
          }
          title="Flat color, heavy titles"
          description="Paper, ink and one green."
          action={
            <>
              <Button size="lg">Primary</Button>
              <Button size="lg" variant="secondary">
                Secondary
              </Button>
            </>
          }
        />
      </Card>
      <Card>
        <CardHeader>
          <div className="flex items-start justify-between gap-2">
            <CardTitle>Retry the upload queue</CardTitle>
            <Badge variant="success" dot>
              Online
            </Badge>
          </div>
          <CardDescription>A card with its badges and actions.</CardDescription>
        </CardHeader>
        <CardContent className="flex flex-wrap gap-1.5">
          <Badge mono>feat/retry-queue</Badge>
          <Badge variant="brand">Brand</Badge>
          <Badge variant="outline">Outline</Badge>
          <Badge variant="danger" dot>
            Failed
          </Badge>
        </CardContent>
        <CardFooter className="flex-wrap">
          <Button>Primary</Button>
          <Button variant="brand">Brand</Button>
          <Button variant="soft">Soft</Button>
          <Button variant="ghost">Ghost</Button>
        </CardFooter>
      </Card>
      <Card variant="flat" className="justify-center">
        <Input aria-label="Name" placeholder="Ada Lovelace" />
        <Input aria-label="Email" aria-invalid defaultValue="ada@" />
        <div className="flex flex-wrap gap-2">
          <Button>Save</Button>
          <Button variant="danger">Delete</Button>
          <Button variant="secondary" disabled>
            Disabled
          </Button>
        </div>
      </Card>
      <Card variant="flat" className="justify-center">
        <LoadingState agent="codex" label="Loading items" />
      </Card>
      <Card className="justify-center">
        <ErrorState
          title="Could not load the items"
          description="Check your connection."
          action={<Button>Try again</Button>}
        />
      </Card>
    </div>
  ),
};
