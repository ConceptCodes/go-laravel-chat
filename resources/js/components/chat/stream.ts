import type { SearchTrace } from './conversations';

type ChatEvent =
    | { type: 'start' | 'tool' }
    | { type: 'text' | 'error'; text: string }
    | { type: 'trace'; step: SearchTrace }
    | { type: 'done'; chatId: number };

interface ChatInput {
    message: string;
    model: string;
    chat_id: number;
    version: number;
}

export async function streamChat(
    input: ChatInput,
    signal: AbortSignal,
    onEvent: (event: ChatEvent) => void,
): Promise<number> {
    const token = document.cookie
        .split('; ')
        .find((part) => part.startsWith('XSRF-TOKEN='))
        ?.slice('XSRF-TOKEN='.length);
    const response = await fetch('/chat/messages', {
        method: 'POST',
        signal,
        headers: {
            Accept: 'application/json',
            'Content-Type': 'application/json',
            ...(token ? { 'X-XSRF-TOKEN': decodeURIComponent(token) } : {}),
        },
        body: JSON.stringify(input),
    });

    if (!response.ok) {
        if (response.status === 429) throw new Error('Too many requests. Try again in a minute.');
        if (response.status === 401 || response.status === 419) {
            throw new Error('Your session expired. Reload the page and sign in again.');
        }
        if (response.status === 422) {
            const { errors } = (await response.json()) as { errors?: Record<string, string[]> };
            const detail = errors?.message?.[0] ?? errors?.model?.[0];
            if (detail) throw new Error(detail);
        }
        throw new Error('Could not send the message. Try again.');
    }
    if (!response.body || !response.headers.get('Content-Type')?.startsWith('application/x-ndjson')) {
        throw new Error('The server returned an unexpected response.');
    }

    const reader = response.body.pipeThrough(new TextDecoderStream()).getReader();
    let buffer = '';
    try {
        for (;;) {
            const { value, done } = await reader.read();
            if (done) throw new Error('The reply was interrupted. Please try again.');
            buffer += value;
            const lines = buffer.split('\n');
            buffer = lines.pop() ?? '';
            for (const line of lines) {
                if (!line.trim()) continue;
                const event = JSON.parse(line) as ChatEvent;
                if (event.type === 'error') throw new Error(event.text);
                if (event.type === 'done') return event.chatId;
                onEvent(event);
            }
        }
    } finally {
        await reader.cancel().catch(() => undefined);
        reader.releaseLock();
    }
}
