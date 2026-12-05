import { Head, Link, useForm } from '@inertiajs/react';
import { AlignLeft, ChevronDown, Compass, LogOut, MessageSquare, PencilLine } from 'lucide-react';

import { Button } from '@/components/ui/button';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuGroup,
    DropdownMenuItem,
    DropdownMenuLabel,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';

interface Props {
    email: string;
}

const promptIdeas = [
    { icon: PencilLine, title: 'Draft', example: 'Write a clear follow-up after a project meeting.' },
    { icon: Compass, title: 'Explore', example: 'Walk me through a topic I’m curious about.' },
    { icon: AlignLeft, title: 'Summarize', example: 'Turn my rough notes into a short action plan.' },
];

export default function Chat({ email }: Props) {
    const logout = useForm({});

    return (
        <div className="grid min-h-dvh grid-rows-[auto_1fr] bg-background text-foreground lg:grid-cols-[16rem_minmax(0,1fr)]">
            <Head title="Chat workspace" />

            <header className="col-span-full flex min-h-16 items-center justify-between gap-4 border-b px-5 sm:px-8">
                <Link
                    href="/"
                    className="flex items-center gap-2.5 rounded-lg text-sm font-semibold focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-ring"
                >
                    <span className="grid size-8 place-items-center rounded-lg bg-primary text-primary-foreground">
                        <MessageSquare aria-hidden="true" className="size-4" />
                    </span>
                    AI Chat
                </Link>

                <DropdownMenu>
                    <DropdownMenuTrigger
                        aria-label="Account menu"
                        disabled={logout.processing}
                        render={<Button variant="outline" className="h-10 gap-2" />}
                    >
                        <span
                            aria-hidden="true"
                            className="grid size-6 place-items-center rounded-full bg-primary text-xs text-primary-foreground"
                        >
                            {email.charAt(0).toUpperCase()}
                        </span>
                        <span className="hidden sm:inline">{logout.processing ? 'Signing out…' : 'Account'}</span>
                        <ChevronDown aria-hidden="true" className="size-3.5 text-muted-foreground" />
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end" className="w-64 max-w-[calc(100vw-2rem)]">
                        <DropdownMenuGroup>
                            <DropdownMenuLabel className="px-2 py-2 break-all">{email}</DropdownMenuLabel>
                            <DropdownMenuSeparator />
                            <DropdownMenuItem
                                disabled={logout.processing}
                                onClick={() => logout.post('/logout')}
                                className="min-h-9 px-2"
                            >
                                <LogOut aria-hidden="true" />
                                Sign out
                            </DropdownMenuItem>
                        </DropdownMenuGroup>
                    </DropdownMenuContent>
                </DropdownMenu>
                {logout.processing && (
                    <span role="status" className="sr-only">
                        Signing out…
                    </span>
                )}
            </header>

            <aside
                aria-labelledby="history-title"
                className="order-last border-t bg-muted/40 px-5 py-6 sm:px-8 lg:order-0 lg:border-t-0 lg:border-r lg:px-6"
            >
                <h2 id="history-title" className="text-sm font-semibold">
                    Conversations
                </h2>
                <p className="mt-2 text-sm text-muted-foreground">No conversations yet.</p>
            </aside>

            <main className="grid min-w-0 place-items-center px-5 py-12 sm:px-8 sm:py-16">
                <div className="w-full max-w-3xl">
                    <section aria-labelledby="workspace-title" className="border-b pb-8 sm:pb-10">
                        <h1
                            id="workspace-title"
                            className="max-w-xl font-serif text-5xl leading-[0.95] tracking-tight text-balance sm:text-7xl"
                        >
                            What’s on your mind?
                        </h1>
                        <p className="mt-4 max-w-md text-sm leading-6 text-muted-foreground sm:text-base">
                            Your workspace is ready. Sending messages will be available once chat is connected.
                        </p>
                    </section>

                    <section aria-labelledby="ideas-title" className="pt-7">
                        <h2 id="ideas-title" className="text-sm font-semibold">
                            Ideas for your first chat
                        </h2>
                        <ul className="mt-4 grid gap-3 sm:grid-cols-3">
                            {promptIdeas.map(({ icon: Icon, title, example }) => (
                                <li key={title} className="rounded-xl border bg-card p-4 text-card-foreground">
                                    <Icon aria-hidden="true" className="size-4 text-muted-foreground" />
                                    <h3 className="mt-3 text-sm font-medium">{title}</h3>
                                    <p className="mt-1 text-sm leading-6 text-muted-foreground">{example}</p>
                                </li>
                            ))}
                        </ul>
                    </section>
                </div>
            </main>
        </div>
    );
}
