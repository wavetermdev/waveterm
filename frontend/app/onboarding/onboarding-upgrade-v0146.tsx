// Copyright 2026, Command Line Inc.
// SPDX-License-Identifier: Apache-2.0

const UpgradeOnboardingModal_v0_14_6_Content = () => {
    return (
        <div className="flex flex-col items-start gap-6 w-full mb-4 unselectable">
            <div className="text-secondary leading-relaxed">
                <p className="mb-0">
                    Wave v0.14.6 makes Wave AI bring-your-own-key only, and includes GPT-6 support, a few new{" "}
                    <code>wsh</code> commands, and dependency updates.
                </p>
            </div>

            <div className="flex w-full items-start gap-4">
                <div className="flex-shrink-0">
                    <i className="text-[24px] text-accent fa-solid fa-key"></i>
                </div>
                <div className="flex flex-col items-start gap-2 flex-1">
                    <div className="text-foreground text-base font-semibold leading-[18px]">
                        Wave AI is now Bring-Your-Own-Key
                    </div>
                    <div className="text-secondary leading-5">
                        The Wave cloud AI provider (and its rate limits and telemetry requirement) has been removed.
                        Wave AI now works with the models you configure yourself &mdash; OpenAI, Anthropic, Gemini,
                        OpenRouter, local models, and any OpenAI-compatible endpoint. If you don&apos;t have any AI
                        modes configured yet, the AI panel will point you to mode configuration. Saved modes that no
                        longer exist fall back to your first configured mode.
                    </div>
                </div>
            </div>

            <div className="flex w-full items-start gap-4">
                <div className="flex-shrink-0">
                    <i className="text-[24px] text-accent fa-solid fa-wrench"></i>
                </div>
                <div className="flex flex-col items-start gap-2 flex-1">
                    <div className="text-foreground text-base font-semibold leading-[18px]">Other Changes</div>
                    <div className="text-secondary leading-5">
                        <ul className="list-disc list-outside space-y-1 pl-5">
                            <li>
                                <strong>GPT-6 Support</strong> &mdash; reasoning summaries now show up for all OpenAI
                                reasoning models
                            </li>
                            <li>
                                New <code>wsh tab list</code> and <code>wsh tab move</code> commands for scriptable tab
                                management
                            </li>
                            <li>
                                <strong>[bugfix]</strong> OSC 8 terminal links now use Wave&apos;s web-link handling
                            </li>
                            <li>
                                <strong>[bugfix]</strong> Preserve reasoning content for DeepSeek chat completions
                            </li>
                            <li>
                                <strong>[bugfix]</strong> <code>wsh</code> can now see unsaved / scratch workspaces
                            </li>
                            <li>Package updates and dependency upgrades</li>
                        </ul>
                    </div>
                </div>
            </div>
        </div>
    );
};

UpgradeOnboardingModal_v0_14_6_Content.displayName = "UpgradeOnboardingModal_v0_14_6_Content";

export { UpgradeOnboardingModal_v0_14_6_Content };
