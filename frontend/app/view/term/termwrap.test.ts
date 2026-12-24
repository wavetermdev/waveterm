// Copyright 2026, Command Line Inc.
// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it, vi } from "vitest";
import { TermWrap } from "./termwrap";

vi.mock("@/app/store/wps", () => ({ getFileSubject: () => ({ subscribe: vi.fn() }) }));
vi.mock("@/app/store/wshclientapi", () => ({ RpcApi: { GetRTInfoCommand: async () => null } }));
vi.mock("@/app/store/wshrpcutil", () => ({ TabRpcClient: {} }));
vi.mock("@/store/global", () => ({
    globalStore: { set: vi.fn() },
    getSettingsKeyAtom: vi.fn(),
    WOS: { makeORef: vi.fn() },
}));
vi.mock("@/store/services", () => ({}));
vi.mock("@/util/platformutil", () => ({ isWindows: () => true }));
vi.mock("./osc-handlers", () => ({}));

describe("Windows terminal startup", () => {
    it("starts the shell once after replay, even when the view is resized during startup", async () => {
        const term = Object.create(TermWrap.prototype);
        const start = vi.fn(() => expect(term.loaded).toBe(true));
        Object.assign(term, {
            loaded: false,
            hasResized: false,
            toDispose: [],
            terminal: { rows: 80, cols: 292, onData: vi.fn(), onSelectionChange: vi.fn() },
            fitAddon: { fit: vi.fn() },
            resyncController: start,
            runProcessIdleTimeout: vi.fn(),
            loadInitialTerminalData: async () => {
                term.handleResize();
                expect(start).not.toHaveBeenCalled();
            },
        });
        term.handleResize();
        expect(start).not.toHaveBeenCalled();
        await term.initTerminal();
        expect(start).toHaveBeenCalledOnce();
        term.handleResize();
        expect(start).toHaveBeenCalledOnce();
    });
});
