import { Bubble, BubbleContent } from '@/components/ui/bubble';
import { Message, MessageContent } from '@/components/ui/message';
import {
    MessageScroller,
    MessageScrollerButton,
    MessageScrollerContent,
    MessageScrollerItem,
    MessageScrollerProvider,
    MessageScrollerViewport,
} from '@/components/ui/message-scroller';

import { AssistantMarkdown } from './AssistantMarkdown';
import { ReplyActions } from './ReplyActions';
import type { Turn } from './conversations';
import { ResearchTrace } from './ResearchTrace';

export function Transcript({
    chatId,
    turns,
    pending,
    streaming,
}: {
    chatId?: number;
    turns: Turn[];
    pending: boolean;
    streaming: boolean;
}) {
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
                                            {!user &&
                                                chatId !== undefined &&
                                                typeof turn.id === 'number' &&
                                                turn.text.trim() && (
                                                    <ReplyActions
                                                        chatId={chatId}
                                                        messageId={turn.id}
                                                        text={turn.text}
                                                        feedback={turn.feedback}
                                                    />
                                                )}
                                        </MessageContent>
                                    </Message>
                                </MessageScrollerItem>
                            );
                        })}
                        {pending && (
                            <MessageScrollerItem messageId="pending">
                                <p className="text-sm text-muted-foreground" role="status">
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
