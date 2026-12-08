// Copyright 2026, Command Line Inc.
// SPDX-License-Identifier: Apache-2.0

import { afterEach, describe, expect, it, vi } from "vitest";

vi.mock("monaco-editor", () => ({}));
vi.mock("@/app/view/codeeditor/codeeditor", () => ({
    CodeEditor: () => null,
}));
vi.mock("electron", () => ({ net: null }));

import { globalStore } from "@/app/store/jotaiStore";
import { makeMockWaveEnv } from "@/preview/mock/mockwaveenv";
import { atom } from "jotai";
import { PreviewModel } from "./preview-model";

function makePreviewModel(blockId: string, meta: MetaType) {
    const env = makeMockWaveEnv({
        mockWaveObjs: {
            [`block:${blockId}`]: {
                otype: "block",
                oid: blockId,
                version: 1,
                meta,
            } as Block,
        },
    });
    const updateMetaSpy = vi.spyOn(env.services.object, "UpdateObjectMeta").mockResolvedValue(undefined);
    const model = new PreviewModel({
        blockId,
        nodeModel: {
            isFocused: atom(true),
            focusNode: () => {},
        } as any,
        tabModel: {} as any,
        waveEnv: env,
    });
    return { env, model, updateMetaSpy };
}

describe("PreviewModel unsaved changes navigation guard", () => {
    afterEach(() => {
        vi.restoreAllMocks();
        vi.unstubAllGlobals();
    });

    it("blocks goHistoryBack when unsaved changes exist and user cancels", async () => {
        const confirmMock = vi.fn(() => false);
        vi.stubGlobal("window", { confirm: confirmMock });

        const { model, updateMetaSpy } = makePreviewModel("preview-back-cancel", {
            file: "/tmp/notes.md",
            edit: true,
            history: ["/tmp"],
        });
        globalStore.set(model.newFileContent, "unsaved edit");

        await model.goHistoryBack();

        expect(confirmMock).toHaveBeenCalledTimes(1);
        expect(updateMetaSpy).not.toHaveBeenCalled();
        expect(globalStore.get(model.newFileContent)).toBe("unsaved edit");
    });

    it("navigates back and clears buffers when user confirms discarding unsaved changes", async () => {
        const confirmMock = vi.fn(() => true);
        vi.stubGlobal("window", { confirm: confirmMock });

        const { model, updateMetaSpy } = makePreviewModel("preview-back-confirm", {
            file: "/tmp/notes.md",
            edit: true,
            history: ["/tmp"],
        });
        globalStore.set(model.newFileContent, "unsaved edit");

        await model.goHistoryBack();

        expect(confirmMock).toHaveBeenCalledTimes(1);
        expect(updateMetaSpy).toHaveBeenCalledWith(
            "block:preview-back-confirm",
            expect.objectContaining({ file: "/tmp", edit: false })
        );
        expect(globalStore.get(model.newFileContent)).toBeNull();
    });

    it("blocks goHistory (parent/file navigation) when unsaved changes exist and user cancels", async () => {
        const confirmMock = vi.fn(() => false);
        vi.stubGlobal("window", { confirm: confirmMock });

        const { model, updateMetaSpy } = makePreviewModel("preview-parent-cancel", {
            file: "/tmp/notes.md",
            edit: true,
        });
        globalStore.set(model.newFileContent, "unsaved edit");

        await model.goHistory("/tmp");

        expect(confirmMock).toHaveBeenCalledTimes(1);
        expect(updateMetaSpy).not.toHaveBeenCalled();
        expect(globalStore.get(model.newFileContent)).toBe("unsaved edit");
    });

    it("navigates without prompting when there are no unsaved changes", async () => {
        const confirmMock = vi.fn(() => false);
        vi.stubGlobal("window", { confirm: confirmMock });

        const { model, updateMetaSpy } = makePreviewModel("preview-clean-back", {
            file: "/tmp/notes.md",
            edit: true,
            history: ["/tmp"],
        });

        await model.goHistoryBack();

        expect(confirmMock).not.toHaveBeenCalled();
        expect(updateMetaSpy).toHaveBeenCalledWith(
            "block:preview-clean-back",
            expect.objectContaining({ file: "/tmp", edit: false })
        );
    });

    it("does not prompt when there is no forward history entry", async () => {
        const confirmMock = vi.fn(() => false);
        vi.stubGlobal("window", { confirm: confirmMock });

        const { model, updateMetaSpy } = makePreviewModel("preview-no-forward", {
            file: "/tmp/notes.md",
            edit: true,
        });
        globalStore.set(model.newFileContent, "unsaved edit");

        await model.goHistoryForward();

        expect(confirmMock).not.toHaveBeenCalled();
        expect(updateMetaSpy).not.toHaveBeenCalled();
    });

    it("guards goHistoryForward when unsaved changes exist and clears buffers on confirm", async () => {
        const confirmMock = vi.fn().mockReturnValueOnce(false).mockReturnValueOnce(true);
        vi.stubGlobal("window", { confirm: confirmMock });

        const { model, updateMetaSpy } = makePreviewModel("preview-forward-guard", {
            file: "/tmp/notes.md",
            edit: true,
            "history:forward": ["/tmp/next.md"],
        });
        globalStore.set(model.newFileContent, "unsaved edit");

        await model.goHistoryForward();
        expect(confirmMock).toHaveBeenCalledTimes(1);
        expect(updateMetaSpy).not.toHaveBeenCalled();
        expect(globalStore.get(model.newFileContent)).toBe("unsaved edit");

        await model.goHistoryForward();
        expect(confirmMock).toHaveBeenCalledTimes(2);
        expect(updateMetaSpy).toHaveBeenCalledWith(
            "block:preview-forward-guard",
            expect.objectContaining({ file: "/tmp/next.md", edit: false })
        );
        expect(globalStore.get(model.newFileContent)).toBeNull();
    });
});
