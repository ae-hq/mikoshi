import type { Meta, StoryObj } from "@storybook/react-vite";

import {
  AgentFigure,
  AgentRelay,
  Alert,
  Avatar,
  Badge,
  Button,
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
  ConfirmDialog,
  CopyBlock,
  EmptyState,
  ErrorState,
  Field,
  Icon,
  Input,
  List,
  ListItem,
  LoadingState,
  Menu,
  MenuContent,
  MenuItem,
  MenuTrigger,
  Prose,
  TextLink,
} from "./index";

const meta = { parameters: { layout: "fullscreen" } } satisfies Meta;

export default meta;

/** Every component together, to judge the look as a whole. */
export const Overview: StoryObj = {
  render: () => (
    <div className="mx-auto grid max-w-5xl gap-4 p-4 lg:grid-cols-2">
      <div className="lg:col-span-2">
        <EmptyState
          size="lg"
          media={
            <div className="flex flex-wrap justify-center">
              <AgentFigure agent="claude" />
              <AgentFigure agent="codex" />
              <AgentFigure agent="gemini" />
            </div>
          }
          title="Quiet, with characters"
          description="Black, white and gray. Green for the one thing that matters."
          action={
            <>
              <Button size="lg" variant="brand">
                Main action
              </Button>
              <Button size="lg" variant="secondary">
                Other action
              </Button>
            </>
          }
        />
      </div>
      <Card className="lg:col-span-2">
        <AgentRelay mode="carried" />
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
          <Badge variant="pending" dot>
            Pending
          </Badge>
          <Badge variant="danger" dot>
            Failed
          </Badge>
        </CardContent>
        <CardFooter className="flex-wrap">
          <Button>Primary</Button>
          <Button variant="secondary">Secondary</Button>
          <Button variant="soft">Soft</Button>
          <Button variant="ghost">Ghost</Button>
        </CardFooter>
      </Card>
      <Card variant="flat" className="justify-center">
        <CopyBlock
          text="make install"
          copyLabel="Copy"
          copiedLabel="Copied"
          failedLabel="Could not copy"
        />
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
      <Card>
        <CardTitle>People</CardTitle>
        <List>
          <ListItem
            media={<Avatar name="Ada Lovelace" />}
            title="Ada Lovelace"
            details="Reading, since this morning"
            actions={
              <ConfirmDialog
                trigger={
                  <Button variant="secondary" size="sm">
                    Remove
                  </Button>
                }
                title="Remove Ada Lovelace?"
                description="You cannot undo this."
                confirmLabel="Remove"
                confirmingLabel="Removing"
                cancelLabel="Cancel"
                failedLabel="Could not remove them. Try again."
                onConfirm={() => Promise.resolve()}
              />
            }
          />
          <ListItem
            media={<Avatar name="Alan Turing" />}
            title={<TextLink href="#overview">Alan Turing</TextLink>}
            details="Away"
            actions={
              <Menu>
                <MenuTrigger>
                  <Button variant="secondary" size="sm">
                    Actions
                    <Icon name="chevron-down" size="sm" />
                  </Button>
                </MenuTrigger>
                <MenuContent>
                  <MenuItem>Write</MenuItem>
                  <MenuItem>Call</MenuItem>
                </MenuContent>
              </Menu>
            }
          />
        </List>
      </Card>
      <Card>
        <Field label="Name" help="Other people see this name." placeholder="Ada Lovelace" />
        <Field label="Email" error="Write the whole address." defaultValue="ada@" />
      </Card>
      <div className="flex flex-col gap-4">
        <Alert variant="info" title="A new version is ready" />
        <Alert variant="success" title="The laptop is connected" />
      </div>
      <div className="flex flex-col gap-4">
        <Alert variant="pending" title="Waiting for the laptop" />
        <Alert variant="danger" title="The laptop did not answer" />
      </div>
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
      <Card className="lg:col-span-2">
        <Prose>
          <p>
            A longer text, with <TextLink href="#overview">a link</TextLink> and some{" "}
            <code>code</code>.
          </p>
          <blockquote>A note that nobody should miss.</blockquote>
        </Prose>
      </Card>
    </div>
  ),
};
