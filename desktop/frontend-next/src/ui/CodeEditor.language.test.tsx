// @vitest-environment jsdom
import { EditorView } from "@codemirror/view";
import { syntaxTree } from "@codemirror/language";
import { cleanup, render, waitFor } from "@testing-library/react";
import { afterEach, expect, it } from "vitest";
import CodeEditor from "./CodeEditor";

afterEach(cleanup);

const view = () => EditorView.findFromDOM(document.querySelector(".cm-editor") as HTMLElement)!;

it.each(["main.cpp", "main.c", "main.h"])("highlights C and C++ source %s", async (path) => {
  render(<CodeEditor path={path} value={"int main() { return 0; }"} dark={false} onChange={() => {}} onSave={() => {}} />);
  await waitFor(() => {
    const tree = syntaxTree(view().state);
    let hasToken = false;
    tree.iterate({ enter: (node) => { if (node.name !== "⚠" && node.name !== "Document" && node.from !== node.to) hasToken = true; } });
    expect(hasToken).toBe(true);
  });
});

it("leaves an unsupported extension as plain text", () => {
  render(<CodeEditor path="notes.txt" value={"int main() { return 0; }"} dark={false} onChange={() => {}} onSave={() => {}} />);
  const tree = syntaxTree(view().state);
  let hasToken = false;
  tree.iterate({ enter: (node) => { if (node.name !== "⚠" && node.name !== "Document" && node.from !== node.to) hasToken = true; } });
  expect(hasToken).toBe(false);
});
