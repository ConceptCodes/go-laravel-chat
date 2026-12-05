export const models = ['Balanced', 'Quick', 'Deep dive'] as const;
export type Model = (typeof models)[number];

export interface Turn {
    id: string;
    role: 'user' | 'assistant';
    text: string;
    model?: Model;
}

export interface Conversation {
    id: string;
    title: string;
    turns: Turn[];
}

export const ideas = [
    {
        title: 'Write a first draft',
        detail: 'Find the words to get started',
        prompt: 'Draft a short, friendly follow-up after a project meeting.',
        reply: 'Subject: A quick follow-up\n\nThanks for making time today. We agreed to share a first draft on Thursday and collect feedback by Monday. I’ll send the draft to this group as soon as it’s ready.\n\nIf I missed anything, feel free to reply here.',
    },
    {
        title: 'Make a plan',
        detail: 'Break a big idea into next steps',
        prompt: 'Help me plan a small weekend side project.',
        reply: 'Pick one outcome you can show someone by Sunday.\n\nSaturday morning: Define who it’s for and sketch the simplest useful version.\nSaturday afternoon: Build one complete path through it.\nSunday: Try it with a friend, fix the roughest part, and write down what you’d do next.',
    },
    {
        title: 'Learn something new',
        detail: 'Get a clear explanation',
        prompt: 'Explain why the sky turns red at sunset.',
        reply: 'At sunset, sunlight takes a longer path through the atmosphere. Air molecules scatter blue light more strongly than red light. With more blue scattered out of the direct beam, the sunlight that reaches your eyes looks orange or red.',
    },
] as const;

export const examples: Conversation[] = [ideas[2], ideas[1], ideas[0]].map((idea, index) => ({
    id: `example-${index}`,
    title: ['Why sunsets turn red', 'Weekend project plan', 'Project meeting follow-up'][index],
    turns: [
        { id: `question-${index}`, role: 'user', text: idea.prompt },
        { id: `answer-${index}`, role: 'assistant', text: idea.reply, model: 'Balanced' },
    ],
}));

export function demoReply(text: string, model: Model) {
    const example = ideas.find((idea) => idea.prompt.toLowerCase() === text.toLowerCase());
    if (example) return example.reply;

    const replies: Record<Model, string> = {
        Balanced:
            'Start by defining what a useful outcome would look like. Then list the pieces you already have, the questions you still need to answer, and the smallest next step you can take.',
        Quick: 'Pick one concrete outcome and write down the smallest action that would move you toward it.',
        'Deep dive':
            'A useful way to approach this is in three passes.\n\n1. Define the result in one sentence.\n2. List the assumptions you would need to test.\n3. Pick a small experiment that answers the biggest open question.',
    };
    return replies[model];
}
