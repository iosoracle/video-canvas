import { afterAll, beforeAll, expect, test } from "bun:test";
import type { ComponentType } from "react";
import type { Editor } from "@tiptap/core";

import { installDom, type DomEnv } from "@/tests/helpers/dom";
import type { PromptEditor as PromptEditorComponent } from "@/components/canvas/prompt-mention";

let dom: DomEnv;
let PromptEditor: ComponentType<React.ComponentProps<typeof PromptEditorComponent>>;

beforeAll(async () => {
  dom = await installDom();
  ({ PromptEditor } = await import("@/components/canvas/prompt-mention"));
});

afterAll(() => dom.restore());

/** 在编辑器上按下一次按键，走真实的 handleKeyDown 链（含插件 keymap），返回是否提交 */
async function press(
  large: boolean,
  init: { key: string; metaKey?: boolean; ctrlKey?: boolean; shiftKey?: boolean },
) {
  let submits = 0;
  const mounted = await dom.mount(
    <PromptEditor
      large={large}
      value="你好"
      onValueChange={() => {}}
      onSubmit={() => {
        submits += 1;
      }}
      placeholder="提示词"
    />,
  );
  try {
    const field = mounted.container.querySelector('[role="textbox"]') as HTMLElement & {
      editor: Editor;
    };
    await dom.act(async () => field.focus());
    const event = new dom.win.KeyboardEvent("keydown", { ...init, cancelable: true });
    await dom.act(async () => {
      field.editor.view.someProp("handleKeyDown", (f) => f(field.editor.view, event));
    });
    return { submits, paragraphs: field.editor.state.doc.childCount };
  } finally {
    await mounted.unmount();
    await dom.flush();
  }
}

test.each([false, true])("小框/大框（large=%s）Enter 只换行不提交", async (large) => {
  const { submits, paragraphs } = await press(large, { key: "Enter" });
  expect(submits).toBe(0);
  expect(paragraphs).toBeGreaterThan(1);
});

test.each([false, true])("小框/大框（large=%s）⌘Enter 与 Ctrl+Enter 才提交", async (large) => {
  expect((await press(large, { key: "Enter", metaKey: true })).submits).toBe(1);
  expect((await press(large, { key: "Enter", ctrlKey: true })).submits).toBe(1);
});

test.each([false, true])("小框/大框（large=%s）Shift+Enter 保持硬换行不提交", async (large) => {
  const { submits } = await press(large, { key: "Enter", shiftKey: true });
  expect(submits).toBe(0);
});
