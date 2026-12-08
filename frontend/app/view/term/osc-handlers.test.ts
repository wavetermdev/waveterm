import { describe, expect, it, vi } from "vitest";

vi.mock("electron", () => ({ net: null }));

import { formatOsc11Response, handleOsc11Command, isClaudeCodeCommand } from "./osc-handlers";

describe("isClaudeCodeCommand", () => {
    it("matches direct Claude Code invocations", () => {
        expect(isClaudeCodeCommand("claude")).toBe(true);
        expect(isClaudeCodeCommand("claude --dangerously-skip-permissions")).toBe(true);
    });

    it("matches Claude Code invocations wrapped with env assignments", () => {
        expect(isClaudeCodeCommand('ANTHROPIC_API_KEY="test" claude')).toBe(true);
        expect(isClaudeCodeCommand("env FOO=bar claude --print")).toBe(true);
    });

    it("ignores other commands", () => {
        expect(isClaudeCodeCommand("claudes")).toBe(false);
        expect(isClaudeCodeCommand("echo claude")).toBe(false);
        expect(isClaudeCodeCommand("ls ~/claude")).toBe(false);
        expect(isClaudeCodeCommand("cat /logs/claude")).toBe(false);
        expect(isClaudeCodeCommand("")).toBe(false);
    });
});

describe("OSC 11 background color query", () => {
    it("formats hex and rgba colors as 16-bit X11 rgb responses", () => {
        expect(formatOsc11Response("#ffffff")).toBe("\x1b]11;rgb:ffff/ffff/ffff\x1b\\");
        expect(formatOsc11Response("#f8f8f2")).toBe("\x1b]11;rgb:f8f8/f8f8/f2f2\x1b\\");
        expect(formatOsc11Response("#1e1e1e80")).toBe("\x1b]11;rgb:1e1e/1e1e/1e1e\x1b\\");
        expect(formatOsc11Response("")).toBeNull();
        expect(formatOsc11Response(null)).toBeNull();
        expect(formatOsc11Response("not-a-color")).toBeNull();
    });

    it("replies with the active light theme background color instead of black", () => {
        const sendDataHandler = vi.fn();
        const handled = handleOsc11Command("?", "osc11-block-1", true, {
            themeBackground: "#fafaf8",
            sendDataHandler,
        } as any);

        expect(handled).toBe(true);
        expect(sendDataHandler).toHaveBeenCalledWith("\x1b]11;rgb:fafa/fafa/f8f8\x1b\\");
    });

    it("ignores non-query OSC 11 sequences and suppresses responses while unloaded", () => {
        const sendDataHandler = vi.fn();
        const termWrap = { themeBackground: "#fafaf8", sendDataHandler } as any;

        expect(handleOsc11Command("rgb:ffff/ffff/ffff", "osc11-block-2", true, termWrap)).toBe(false);
        expect(handleOsc11Command("?", "osc11-block-2", false, termWrap)).toBe(true);
        expect(sendDataHandler).not.toHaveBeenCalled();
    });
});
