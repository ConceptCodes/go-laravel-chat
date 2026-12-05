import { Search } from 'lucide-react';

import {
    Trace,
    TraceCollapsible,
    TraceCollapsibleContent,
    TraceCollapsibleTrigger,
    TraceDescription,
    TraceIcon,
    TraceLine,
    TraceTitle,
} from '@/components/ui/trace';

import { safeWebURL } from './AssistantMarkdown';
import type { SearchTrace } from './conversations';

export function ResearchTrace({ steps, live }: { steps: SearchTrace[]; live: boolean }) {
    return (
        <Trace role="group" aria-label="Research activity" className="mb-2">
            <TraceCollapsible defaultOpen={live}>
                <TraceCollapsibleTrigger>
                    <TraceLine>
                        <TraceIcon>
                            <Search />
                        </TraceIcon>
                        <TraceTitle>Research activity</TraceTitle>
                        <TraceDescription>{steps.length === 1 ? '1 step' : `${steps.length} steps`}</TraceDescription>
                    </TraceLine>
                </TraceCollapsibleTrigger>
                <TraceCollapsibleContent className="grid gap-3 text-sm">
                    {steps.map((step) => {
                        const count = step.sources?.length ?? 0;
                        const running = step.status === 'running';
                        const failed = step.status === 'failed';
                        return (
                            <div key={step.id} className="min-w-0">
                                <TraceLine status={running ? 'running' : failed ? 'error' : undefined}>
                                    <TraceTitle>
                                        {running
                                            ? 'Searching the web…'
                                            : failed
                                              ? 'Web search failed'
                                              : 'Searched the web'}
                                    </TraceTitle>
                                    {step.status === 'completed' && (
                                        <TraceDescription>
                                            {count === 1 ? '1 source' : `${count} sources`}
                                        </TraceDescription>
                                    )}
                                </TraceLine>
                                {step.query && <p>{step.query}</p>}
                                {count > 0 && (
                                    <ul aria-label="Sources found" className="mt-1 grid gap-1">
                                        {step.sources?.map((source, index) => {
                                            const href = safeWebURL(source.url);
                                            if (!href) return null;
                                            return (
                                                <li key={`${index}-${href}`}>
                                                    <a
                                                        className="text-primary underline underline-offset-2"
                                                        href={href}
                                                        target="_blank"
                                                        rel="noreferrer"
                                                    >
                                                        {source.title || source.url}
                                                    </a>
                                                </li>
                                            );
                                        })}
                                    </ul>
                                )}
                            </div>
                        );
                    })}
                </TraceCollapsibleContent>
            </TraceCollapsible>
        </Trace>
    );
}
