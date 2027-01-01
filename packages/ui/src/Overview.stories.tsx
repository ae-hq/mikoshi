import type { Meta, StoryObj } from "@storybook/react-vite";

import {
  AgentFigure,
  AgentProcession,
  AgentRelay,
  Alert,
  Avatar,
  Badge,
  Button,
  ButtonRow,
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
  NotchBox,
  Prose,
  TextLink,
  TitleBlock,
} from "./index";

const meta = { parameters: { layout: "fullscreen" } } satisfies Meta;

export default meta;

/** Every component together, to judge the look as a whole. */
export const Overview: StoryObj = {
  render: () => (
    <div className="mx-auto grid max-w-5xl gap-4 p-4 lg:grid-cols-2">
      <TitleBlock
        className="lg:col-span-2"
        lines={["Black and", "white, with", "fur"]}
        note="Nothing in between."
        figure={<AgentFigure agent="claude" facing="left" />}
      >
        <ButtonRow>
          <Button>Main action</Button>
          <Button variant="secondary">Other action</Button>
        </ButtonRow>
      </TitleBlock>
      <NotchBox
        variant="solid"
        className="lg:col-span-2"
        topLeft="A solid block swaps everything inside."
        bottomLeft="Black: yours."
        bottomRight="White: theirs."
      >
        <AgentProcession />
      </NotchBox>
      <NotchBox topLeft="Ada, 14:02" bottomRight="payments/retry.go, line 42">
        <p className="text-lg">Why does the payment job retry 7 times?</p>
      </NotchBox>
      <EmptyState
        media={<AgentFigure agent="gemini" owner="theirs" pose="sit" mood="asleep" />}
        title="Nothing here yet"
        description="What an empty page looks like."
      />
      <Card className="lg:col-span-2">
        <AgentRelay mode="carried" />
      </Card>
      <Card>
        <CardHeader>
          <div className="flex items-start justify-between gap-2">
            <CardTitle>Retry the upload queue</CardTitle>
            <Badge mark="on">Online</Badge>
          </div>
          <CardDescription>A card with its badges and actions.</CardDescription>
        </CardHeader>
        <CardContent className="flex flex-wrap gap-1.5">
          <Badge mono>feat/retry-queue</Badge>
          <Badge variant="solid">Solid</Badge>
          <Badge mark="off">Offline</Badge>
        </CardContent>
        <CardFooter className="flex-wrap">
          <Button>Primary</Button>
          <Button variant="secondary">Secondary</Button>
          <Button variant="ghost">Ghost</Button>
        </CardFooter>
      </Card>
      <Card className="justify-center">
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
          <Button variant="ghost">Back</Button>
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
      <Card className="justify-center">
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
