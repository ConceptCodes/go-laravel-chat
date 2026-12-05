import type { Feedback } from './conversations';

interface ChatInput {
    message: string;
    model: string;
    chat_id: number;
    version: number;
}

async function request(
    path: string,
    method: string,
    body?: ChatInput | { rating: Feedback | 'clear' },
): Promise<Response> {
    const token = document.cookie
        .split('; ')
        .find((part) => part.startsWith('XSRF-TOKEN='))
        ?.slice('XSRF-TOKEN='.length);
    const response = await fetch(path, {
        method,
        headers: {
            Accept: 'application/json',
            'Content-Type': 'application/json',
            ...(token ? { 'X-XSRF-TOKEN': decodeURIComponent(token) } : {}),
        },
        body: body ? JSON.stringify(body) : undefined,
    });

    if (response.ok) return response;
    if (response.status === 429) throw new Error('Too many requests. Try again in a minute.');
    if (response.status === 401 || response.status === 419) {
        throw new Error('Your session expired. Reload the page and sign in again.');
    }
    if (response.status === 422) {
        const { errors } = (await response.json()) as { errors?: Record<string, string[]> };
        const detail = errors?.message?.[0] ?? errors?.model?.[0];
        if (detail) throw new Error(detail);
    }
    throw new Error('Could not update the conversation. Try again.');
}

export async function sendChat(input: ChatInput): Promise<number> {
    const response = await request('/chat/messages', 'POST', input);
    const { chatId } = (await response.json()) as { chatId: number };
    return chatId;
}

export async function stopChat(id: number, version: number): Promise<void> {
    await request(`/chat/${id}/reply/${version}`, 'DELETE');
}

export async function rateReply(chatId: number, messageId: number, rating: Feedback | 'clear'): Promise<void> {
    await request(`/chat/${chatId}/messages/${messageId}/feedback`, 'PUT', { rating });
}

export interface ChatBroadcast {
    key: string;
    url: string;
}

export async function watchChat(id: number, live: ChatBroadcast, refresh: () => void): Promise<() => void> {
    const [{ default: Echo }, { default: Pusher }] = await Promise.all([import('laravel-echo'), import('pusher-js')]);
    const url = new URL(live.url);
    const forceTLS = url.protocol === 'https:';
    const echo = new Echo({
        broadcaster: 'reverb',
        Pusher,
        key: live.key,
        wsHost: url.hostname,
        wsPort: Number(url.port || 80),
        wssPort: Number(url.port || 443),
        forceTLS,
        enabledTransports: ['ws', 'wss'],
        authEndpoint: '/broadcasting/auth',
    });
    echo.private(`chat.${id}`).listen('.reply.updated', refresh).subscribed(refresh);
    return () => echo.disconnect();
}
