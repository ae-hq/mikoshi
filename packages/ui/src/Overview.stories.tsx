import type { Meta, StoryObj } from "@storybook/react-vite";

import {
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
  Orbs,
  Spotlight,
} from "./index";

const meta = { parameters: { layout: "fullscreen" } } satisfies Meta;

export default meta;

/** Every component together, to judge the look as a whole. */
export const Overview: StoryObj = {
  render: () => (
    <div className="mx-auto grid max-w-5xl gap-2 p-2 lg:grid-cols-2">
      <Spotlight className="lg:col-span-2">
        <EmptyState
          size="lg"
          media={<Orbs size="lg" />}
          title="Two lights that meet"
          description="Ink and paper everywhere, color only where something is alive."
          action={
            <>
              <Button size="lg">Primary</Button>
              <Button size="lg" variant="secondary">
                Secondary
              </Button>
            </>
          }
        />
      </Spotlight>
      <Card variant="tray">
        <Card>
          <CardHeader>
            <div className="flex items-center justify-between gap-2">
              <CardTitle>Retry the upload queue</CardTitle>
              <Badge variant="success" dot>
                Online
              </Badge>
            </div>
            <CardDescription>A card in a tray, with its badges and actions.</CardDescription>
          </CardHeader>
          <CardContent className="flex flex-wrap gap-1.5">
            <Badge mono>feat/retry-queue</Badge>
            <Badge variant="brand">Brand</Badge>
            <Badge variant="info">Info</Badge>
            <Badge variant="danger" dot>
              Failed
            </Badge>
          </CardContent>
          <CardFooter>
            <Button size="sm">Primary</Button>
            <Button size="sm" variant="soft">
              Soft
            </Button>
            <Button size="sm" variant="ghost">
              Ghost
            </Button>
          </CardFooter>
        </Card>
        <Card className="grow justify-center gap-3">
          <Input aria-label="Name" placeholder="Ada Lovelace" />
          <Input aria-label="Email" aria-invalid defaultValue="ada@" />
          <div className="flex gap-2">
            <Button>Save</Button>
            <Button variant="danger">Delete</Button>
            <Button variant="secondary" disabled>
              Disabled
            </Button>
          </div>
        </Card>
      </Card>
      <Card variant="tray">
        <Card className="grow justify-center">
          <LoadingState label="Loading items" />
        </Card>
        <Card className="grow justify-center">
          <ErrorState
            title="Could not load the items"
            description="Check your connection."
            action={<Button size="sm">Try again</Button>}
          />
        </Card>
      </Card>
    </div>
  ),
};
