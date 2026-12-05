export type Feedback = 'up' | 'down';

export interface Turn {
    id: number | 'pending-user' | 'pending-assistant';
    role: 'user' | 'assistant';
    text: string;
    trace?: SearchTrace[];
    followUps?: string[];
    feedback?: Feedback;
}

export interface SearchTrace {
    id: string;
    kind?: 'load_skill' | 'read_skill_reference';
    skill?: string;
    reference?: string;
    query?: string;
    status: 'running' | 'completed' | 'failed';
    sources?: { title: string; url: string }[];
}

export interface Conversation {
    id: number;
    title: string;
    titlePending: boolean;
}

export interface ActiveConversation {
    id: number;
    version: number;
    turns: Turn[];
    reply?: {
        status: 'pending' | 'stopped' | 'failed';
        prompt: string;
        model: string;
        text: string;
        trace?: SearchTrace[];
    };
}

export const ideas = [
    {
        title: 'Compare tools',
        detail: 'Weigh tradeoffs with sources',
        prompt: 'Compare managed Postgres hosting options for a small Go app. Cite official documentation.',
    },
    {
        title: 'Check a claim',
        detail: 'Find the primary evidence',
        prompt: 'Check whether PostgreSQL supports online index creation and explain its limitations.',
    },
    {
        title: 'Research an approach',
        detail: 'Understand the options',
        prompt: 'Research options for running background jobs in a Go web app and explain when each fits.',
    },
] as const;
