import { Check, Copy, Orbit } from 'lucide-react';
import { useState } from 'react';

import { Bubble, BubbleContent } from '@/components/ui/bubble';
import { Button } from '@/components/ui/button';
import { Message, MessageAvatar, MessageContent, MessageHeader } from '@/components/ui/message';
import {
    MessageScroller,
    MessageScrollerButton,
    MessageScrollerContent,
    MessageScrollerItem,
    MessageScrollerProvider,
    MessageScrollerViewport,
} from '@/components/ui/message-scroller';

import type { Turn } from './demo';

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

export function Transcript({ turns, pending }: { turns: Turn[]; pending: boolean }) {
    return (
        <MessageScrollerProvider autoScroll defaultScrollPosition="end">
            <MessageScroller className="min-h-0 flex-1">
                <MessageScrollerViewport className="h-full">
                    <MessageScrollerContent
                        className="mx-auto max-w-3xl gap-7 px-4 py-7 sm:px-8"
                        role="log"
                        aria-label="Conversation"
                    >
                        {turns.map((turn) => {
                            const user = turn.role === 'user';
                            return (
                                <MessageScrollerItem key={turn.id} messageId={turn.id}>
                                    <Message align={user ? 'end' : 'start'}>
                                        {!user && (
                                            <MessageAvatar>
                                                <span className="grid size-8 place-items-center rounded-xl bg-accent text-accent-foreground">
                                                    <Orbit className="size-4" />
                                                </span>
                                            </MessageAvatar>
                                        )}
                                        <MessageContent className="min-w-0">
                                            <MessageHeader>
                                                {user ? 'You' : `Signal · ${turn.model} · Demo`}
                                            </MessageHeader>
                                            <Bubble align={user ? 'end' : 'start'} variant={user ? 'tinted' : 'ghost'}>
                                                <BubbleContent className="text-sm leading-7 whitespace-pre-wrap [overflow-wrap:anywhere]">
                                                    {turn.text}
                                                </BubbleContent>
                                            </Bubble>
                                            {!user && <CopyReply text={turn.text} />}
                                        </MessageContent>
                                    </Message>
                                </MessageScrollerItem>
                            );
                        })}
                        {pending && (
                            <MessageScrollerItem messageId="pending">
                                <p className="pl-11 text-sm text-muted-foreground" role="status">
                                    Preparing demo reply…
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
