// Copyright 2026, Command Line Inc.
// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from "vitest";
import { getDirectorySizing } from "./directorysize";

describe("directory sizing", () => {
    it.each([undefined, 0, -1, NaN, Infinity])("keeps the compact defaults for %s", (value) => {
        expect(getDirectorySizing(value)).toBeNull();
    });

    it("scales names, icons and details together and allows room for each column", () => {
        const { style, columns } = getDirectorySizing(18);
        expect(style).toEqual({
            "--dir-name-size": "18px",
            "--dir-icon-size": "22px",
            "--dir-detail-size": "16px",
        });
        expect(columns.logo).toBeGreaterThanOrEqual(22 * 1.25 + 8);
        expect(columns.name).toBe(300);
        expect(columns.modtime).toBeGreaterThanOrEqual(12 * 16 * 0.6 + 20);
        for (const [key, width] of Object.entries(columns)) {
            expect(width).toBeGreaterThan(getDirectorySizing(12).columns[key]);
        }
    });

    it("preserves fractional values within the supported range and clamps at both ends", () => {
        expect(getDirectorySizing(1)).toEqual(getDirectorySizing(12));
        expect(getDirectorySizing(16.5).style["--dir-name-size"]).toBe("16.5px");
        expect(getDirectorySizing(80)).toEqual(getDirectorySizing(32));
    });
});
