// Copyright 2026, Command Line Inc.
// SPDX-License-Identifier: Apache-2.0

import { boundNumber } from "@/util/util";

export function getDirectorySizing(value?: number) {
    if (!Number.isFinite(value) || value <= 0) {
        return null;
    }
    const name = boundNumber(value, 12, 32);
    const icon = name + 4;
    const detail = name - 2;
    return {
        style: {
            "--dir-name-size": name + "px",
            "--dir-icon-size": icon + "px",
            "--dir-detail-size": detail + "px",
        },
        // Allow for fixed-width icons, cell padding, column dividers and the sort arrow.
        columns: {
            logo: Math.ceil(1.25 * icon + 10),
            name: Math.ceil((200 * name) / 12),
            modestr: Math.ceil(6.7 * detail + 20),
            modtime: Math.ceil(8 * detail + 30),
            size: Math.ceil(4.5 * detail + 20),
            type: Math.ceil(8 * detail + 16),
        },
    };
}
