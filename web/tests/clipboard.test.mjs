import test from "node:test";
import assert from "node:assert/strict";
import { copyText } from "../src/lib/clipboard.ts";

function setNavigator(t, value) {
  const original = Object.getOwnPropertyDescriptor(globalThis, "navigator");
  Object.defineProperty(globalThis, "navigator", { configurable: true, value });
  t.after(() => {
    if (original) Object.defineProperty(globalThis, "navigator", original);
    else delete globalThis.navigator;
  });
}

test("copies text when clipboard access succeeds", async (t) => {
  const writes = [];
  setNavigator(t, { clipboard: { writeText: async (text) => { writes.push(text); } } });
  assert.equal(await copyText("example"), true);
  assert.deepEqual(writes, ["example"]);
});

test("reports unavailable clipboard access", async (t) => {
  setNavigator(t, undefined);
  assert.equal(await copyText("example"), false);
});

test("reports a missing clipboard API", async (t) => {
  setNavigator(t, {});
  assert.equal(await copyText("example"), false);
});

test("reports blocked clipboard access", async (t) => {
  setNavigator(t, { clipboard: { writeText: async () => { throw new Error("blocked"); } } });
  assert.equal(await copyText("example"), false);
});

test("reports synchronous clipboard errors", async (t) => {
  setNavigator(t, { clipboard: { writeText: () => { throw new Error("blocked"); } } });
  assert.equal(await copyText("example"), false);
});
