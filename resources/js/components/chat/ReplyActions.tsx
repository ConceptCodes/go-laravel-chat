import { Check, Copy, ThumbsDown, ThumbsUp } from 'lucide-react';
import { useState } from 'react';

import { MessageAction, MessageActions } from '@/components/ui/message';
import { toast } from '@/components/ui/toast';

import type { Feedback } from './conversations';
import { rateReply } from './stream';

export function ReplyActions({
    chatId,
    messageId,
    text,
    feedback,
}: {
    chatId: number;
    messageId: number;
    text: string;
    feedback?: Feedback;
}) {
    const [savedFeedback, setSavedFeedback] = useState<Feedback | 'clear'>();
    const [saving, setSaving] = useState(false);
    const [copied, setCopied] = useState(false);
    const [status, setStatus] = useState('');
    const rating = savedFeedback ?? feedback;

    async function copy() {
        try {
            await navigator.clipboard.writeText(text);
            setCopied(true);
            setStatus('Reply copied');
        } catch {
            toast.add({
                title: 'Couldn’t copy reply',
                description: 'Select the reply to copy it manually.',
                type: 'error',
                timeout: 0,
            });
        }
    }

    async function rate(value: Feedback) {
        if (saving) return;
        const next = rating === value ? 'clear' : value;
        setSaving(true);
        setStatus('');
        try {
            await rateReply(chatId, messageId, next);
            setSavedFeedback(next);
            setStatus(next === 'clear' ? 'Feedback removed' : 'Feedback saved');
        } catch (error) {
            setStatus(error instanceof Error ? error.message : 'Couldn’t save feedback. Try again.');
        } finally {
            setSaving(false);
        }
    }

    return (
        <MessageActions role="group" aria-label="Reply actions">
            <MessageAction label="Copy reply" onClick={() => void copy()}>
                {copied ? <Check /> : <Copy />}
            </MessageAction>
            <MessageAction
                label="Good response"
                aria-pressed={rating === 'up'}
                disabled={saving}
                className="aria-pressed:bg-accent aria-pressed:text-accent-foreground"
                onClick={() => void rate('up')}
            >
                <ThumbsUp />
            </MessageAction>
            <MessageAction
                label="Bad response"
                aria-pressed={rating === 'down'}
                disabled={saving}
                className="aria-pressed:bg-accent aria-pressed:text-accent-foreground"
                onClick={() => void rate('down')}
            >
                <ThumbsDown />
            </MessageAction>
            <span role="status" className="ml-1 text-xs text-muted-foreground">
                {status}
            </span>
        </MessageActions>
    );
}
