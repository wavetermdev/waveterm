// Copyright 2025, Command Line Inc.
// SPDX-License-Identifier: Apache-2.0

import { cn } from "@/util/util";
import { WaveAIModel } from "./waveai-model";

interface NoModesConfiguredMessageProps {
    className?: string;
}

const NoModesConfiguredMessage = ({ className }: NoModesConfiguredMessageProps) => {
    const handleConfigure = () => {
        WaveAIModel.getInstance().openWaveAIConfig();
    };

    return (
        <div className={cn("flex flex-col h-full", className)}>
            <div className="flex-grow"></div>
            <div className="flex items-center justify-center p-8 text-center">
                <div className="max-w-md space-y-6">
                    <div className="space-y-4">
                        <i className="fa fa-sparkles text-accent text-5xl"></i>
                        <h2 className="text-2xl font-semibold text-foreground">Wave AI</h2>
                        <p className="text-secondary leading-relaxed">
                            Wave AI works with your own API key. Configure a mode for OpenAI, Anthropic, Google Gemini,
                            OpenRouter, or a local model (Ollama, etc.) to get started.
                        </p>
                    </div>
                    <button
                        onClick={handleConfigure}
                        className="bg-accent/80 hover:bg-accent text-background px-4 py-2 rounded-lg font-medium cursor-pointer"
                    >
                        Configure AI Modes
                    </button>
                    <div className="text-xs text-secondary">
                        <a
                            href="https://docs.waveterm.dev/waveai-modes"
                            target="_blank"
                            rel="noopener noreferrer"
                            className="!text-secondary hover:!text-accent/80 cursor-pointer"
                        >
                            Wave AI modes documentation
                        </a>
                    </div>
                </div>
            </div>
            <div className="flex-grow-[2]"></div>
        </div>
    );
};

NoModesConfiguredMessage.displayName = "NoModesConfiguredMessage";

export { NoModesConfiguredMessage };
