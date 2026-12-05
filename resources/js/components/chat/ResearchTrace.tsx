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

export function ResearchTrace({ steps }: { steps: SearchTrace[] }) {
    return (
        <Trace role="group" aria-label="Research activity" className="mb-2">
            {steps.map((step) => {
                const count = step.sources?.length ?? 0;
                const line = (
                    <TraceLine status={step.failed ? 'error' : undefined}>
                        <TraceIcon>
                            <Search />
                        </TraceIcon>
                        <TraceTitle>{step.failed ? 'Web search failed' : 'Searched the web'}</TraceTitle>
                        {!step.failed && (
                            <TraceDescription>{count === 1 ? '1 source' : `${count} sources`}</TraceDescription>
                        )}
                    </TraceLine>
                );

                if (!step.query && !count) return <div key={step.id}>{line}</div>;

                return (
                    <TraceCollapsible key={step.id}>
                        <TraceCollapsibleTrigger>{line}</TraceCollapsibleTrigger>
                        <TraceCollapsibleContent className="text-sm">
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
                        </TraceCollapsibleContent>
                    </TraceCollapsible>
                );
            })}
        </Trace>
    );
}
