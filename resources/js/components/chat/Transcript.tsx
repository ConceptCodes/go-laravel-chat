import { Check, Copy, Orbit } from 'lucide-react';
import { useState } from 'react';

import { Bubble, BubbleContent } from '@/components/ui/bubble';
import { Button } from '@/components/ui/button';
import { Message, MessageAvatar, MessageContent } from '@/components/ui/message';
import {
    MessageScroller,
    MessageScrollerButton,
    MessageScrollerContent,
    MessageScrollerItem,
    MessageScrollerProvider,
    MessageScrollerViewport,
} from '@/components/ui/message-scroller';

import { AssistantMarkdown } from './AssistantMarkdown';
import type { Turn } from './conversations';
import { ResearchTrace } from './ResearchTrace';

function CopyReply({ text }: { text: string }) {
    const [status, setStatus] = useState('');
    async function copy() {
        try {
            await navigator.clipboard.writeText(text);
            setStatus('Reply copied');
        } catch {
            setStatus('Couldn’t copy. Select the reply to copy it.');
        }
    }

    return (
        <div className="flex items-center gap-2 text-xs text-muted-foreground">
            <Button variant="ghost" size="icon-sm" aria-label="Copy reply" onClick={() => void copy()}>
                {status === 'Reply copied' ? <Check /> : <Copy />}
            </Button>
            <span role="status">{status}</span>
        </div>
    );
}

export function Transcript({ turns, pending, streaming }: { turns: Turn[]; pending: boolean; streaming: boolean }) {
    const latestAssistant = streaming ? 'pending-assistant' : turns.findLast((turn) => turn.role === 'assistant')?.id;

    return (
        <MessageScrollerProvider autoScroll defaultScrollPosition="end">
            <MessageScroller className="min-h-0 flex-1">
                <MessageScrollerViewport className="h-full">
                    <MessageScrollerContent
                        className="mx-auto max-w-3xl gap-7 px-4 py-7 sm:px-8"
                        role="log"
                        aria-live={streaming ? 'off' : 'polite'}
                        aria-label="Conversation"
                    >
                        {turns.map((turn) => {
                            const user = turn.role === 'user';
                            const researching = streaming && !turn.text.trim();
                            return (
                                <MessageScrollerItem key={turn.id} messageId={String(turn.id)}>
                                    <Message
                                        align={user ? 'end' : 'start'}
                                        role="group"
                                        aria-label={user ? 'Your message' : 'Signal reply'}
                                    >
                                        {!user && (
                                            <MessageAvatar>
                                                <span className="grid size-8 place-items-center rounded-xl bg-accent text-accent-foreground">
                                                    <Orbit className="size-4" />
                                                </span>
                                            </MessageAvatar>
                                        )}
                                        <MessageContent className="min-w-0">
                                            {turn.id === latestAssistant && turn.trace?.length ? (
                                                <ResearchTrace
                                                    key={researching ? 'researching' : 'answered'}
                                                    steps={turn.trace}
                                                    live={researching}
                                                />
                                            ) : null}
                                            {user ? (
                                                <Bubble align="end" variant="tinted">
                                                    <BubbleContent className="text-sm leading-7 whitespace-pre-wrap">
                                                        {turn.text}
                                                    </BubbleContent>
                                                </Bubble>
                                            ) : turn.text ? (
                                                <AssistantMarkdown text={turn.text} />
                                            ) : null}
                                            {!user && turn.id !== 'pending-assistant' && <CopyReply text={turn.text} />}
                                        </MessageContent>
                                    </Message>
                                </MessageScrollerItem>
                            );
                        })}
                        {pending && (
                            <MessageScrollerItem messageId="pending">
                                <p className="pl-11 text-sm text-muted-foreground" role="status">
                                    Preparing reply…
                                </p>
                            </MessageScrollerItem>
                        )}
                    </MessageScrollerContent>
                </MessageScrollerViewport>
                <MessageScrollerButton aria-label="Jump to latest message" />
            </MessageScroller>
        </MessageScrollerProvider>
    );
}
