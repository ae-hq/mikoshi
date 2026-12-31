import type { Meta, StoryObj } from "@storybook/react-vite";

import { Prose } from "./Prose";

const meta = { component: Prose } satisfies Meta<typeof Prose>;

export default meta;

export const Default: StoryObj<typeof meta> = {
  render: () => (
    <Prose className="max-w-2xl">
      <p>
        A long text keeps short lines, and <strong>few</strong> styles. Run <code>make help</code>{" "}
        to list the commands.
      </p>
      <blockquote>A note that nobody should miss.</blockquote>
      <h2>A part</h2>
      <ul>
        <li>One thing</li>
        <li>Another one</li>
      </ul>
      <h3>A smaller part</h3>
      <ol>
        <li>First</li>
        <li>Then</li>
      </ol>
      <table>
        <thead>
          <tr>
            <th scope="col">Name</th>
            <th scope="col">Use</th>
          </tr>
        </thead>
        <tbody>
          <tr>
            <td>
              <code>PORT</code>
            </td>
            <td>Where the server listens</td>
          </tr>
        </tbody>
      </table>
    </Prose>
  ),
};
