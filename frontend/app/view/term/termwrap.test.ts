// Copyright 2026, Command Line Inc.
// SPDX-License-Identifier: Apache-2.0

import { Terminal } from "@xterm/xterm";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { TermWrap } from "./termwrap";

vi.mock("@/store/global", () => ({}));
vi.mock("@/app/store/badge", () => ({}));
vi.mock("@/app/store/wps", () => ({}));
vi.mock("@/app/store/wshclientapi", () => ({}));
vi.mock("@/app/store/wshrpcutil", () => ({}));
vi.mock("@/store/services", () => ({}));

function makeTermWrap(): TermWrap {
    const connectElem = { addEventListener: vi.fn(), removeEventListener: vi.fn() } as unknown as HTMLDivElement;
    return new TermWrap("tab", "block", connectElem, { cols: 20, rows: 5, allowProposedApi: true }, {});
}

async function getCursorXAfterWrite(data: string): Promise<number> {
    const { terminal } = makeTermWrap();
    await new Promise<void>((resolve) => terminal.write(data, resolve));
    return terminal.buffer.active.cursorX;
}

describe("TermWrap character widths", () => {
    beforeEach(() => {
        vi.spyOn(Terminal.prototype, "open").mockImplementation(() => {});
        vi.spyOn(TermWrap.prototype, "handleResize").mockImplementation(() => {});
    });

    afterEach(() => {
        vi.restoreAllMocks();
    });

    it("treats emoji as two cells wide", async () => {
        expect(await getCursorXAfterWrite("👑")).toBe(2);
        expect(await getCursorXAfterWrite("🥑")).toBe(2);
    });

    it("wraps at the right column when a line contains an emoji", async () => {
        const { terminal } = makeTermWrap();
        await new Promise<void>((resolve) => terminal.write("👑" + "a".repeat(18) + "2. b", resolve));
        expect(terminal.buffer.active.getLine(0).translateToString(true)).toBe("👑" + "a".repeat(18));
        expect(terminal.buffer.active.getLine(1).translateToString(true)).toBe("2. b");
    });

    it("keeps ascii at one cell and CJK at two cells", async () => {
        expect(await getCursorXAfterWrite("ab")).toBe(2);
        expect(await getCursorXAfterWrite("中")).toBe(2);
    });
});
