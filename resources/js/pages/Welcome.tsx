import { Head, Link } from '@inertiajs/react';
import { ArrowRight, MessageSquare } from 'lucide-react';

import { buttonVariants } from '@/components/ui/button';
import { cn } from '@/lib/utils';

import sky from '../../images/sky.webp';

interface Props {
    laravelVersion: string;
}

export default function Welcome({ laravelVersion }: Props) {
    return (
        <div className="flex min-h-dvh flex-col bg-background text-foreground">
            <Head title="Welcome to AI Chat" />

            <div className="mx-auto flex w-full max-w-7xl flex-1 flex-col px-5 sm:px-8 lg:px-12">
                <header className="flex min-h-20 items-center gap-3 border-b">
                    <span className="grid size-9 place-items-center rounded-xl bg-primary text-primary-foreground">
                        <MessageSquare aria-hidden="true" className="size-4" />
                    </span>
                    <span className="text-sm font-semibold">AI Chat</span>
                </header>

                <main className="grid flex-1 items-center gap-10 py-12 sm:py-16 lg:grid-cols-[0.85fr_1.15fr] lg:gap-16">
                    <section aria-labelledby="welcome-title">
                        <h1
                            id="welcome-title"
                            className="max-w-xl font-serif text-6xl leading-[0.94] tracking-tight text-balance sm:text-7xl xl:text-[5.75rem]"
                        >
                            Start with a question.
                        </h1>
                        <p className="mt-6 max-w-sm text-base leading-7 text-muted-foreground sm:text-lg">
                            An AI chat workspace for exploring ideas, making sense of a topic, and getting a first draft
                            on the page.
                        </p>

                        <div className="mt-8 flex flex-wrap items-center gap-x-4 gap-y-3">
                            <Link href="/chat" className={cn(buttonVariants(), 'h-11 gap-2 px-4')}>
                                Open chat
                                <ArrowRight aria-hidden="true" />
                            </Link>
                            <p className="text-sm text-muted-foreground">Access is by invitation.</p>
                        </div>
                    </section>

                    <figure className="relative isolate overflow-hidden rounded-3xl bg-[#321e27] p-4 pt-20 sm:p-8 sm:pt-28 lg:p-10 lg:pt-32">
                        <img
                            src={sky}
                            alt=""
                            width={1672}
                            height={941}
                            className="pointer-events-none absolute inset-0 -z-10 size-full object-cover object-top"
                        />
                        <div
                            aria-hidden="true"
                            className="absolute inset-0 -z-10 bg-linear-to-b from-[#25131b]/20 via-[#321e27]/45 to-[#321e27]"
                        />

                        <div className="mx-auto max-w-md rounded-2xl border bg-card text-card-foreground shadow-xl">
                            <figcaption className="border-b px-5 py-4 text-sm font-medium">
                                Example conversation
                            </figcaption>
                            <div className="grid gap-5 p-5 text-sm leading-6 sm:p-6">
                                <div className="grid max-w-[90%] gap-1 justify-self-end rounded-2xl rounded-tr-sm bg-muted px-4 py-3">
                                    <p className="text-xs font-medium text-muted-foreground">You</p>
                                    <p>Why does the sky turn red at sunset?</p>
                                </div>
                                <div className="grid gap-1">
                                    <p className="text-xs font-medium text-muted-foreground">Assistant</p>
                                    <p>
                                        At sunset, sunlight travels through more of the atmosphere. More blue light
                                        scatters out of the direct path, so more of the red and orange light reaches
                                        your eyes.
                                    </p>
                                </div>
                            </div>
                        </div>
                    </figure>
                </main>

                <footer className="flex min-h-16 flex-wrap items-center justify-between gap-x-5 gap-y-2 border-t py-3 text-sm text-muted-foreground">
                    <p>
                        Built with Laravel for Go <span className="font-mono text-xs">v{laravelVersion}</span>
                    </p>
                    <a
                        href="https://laravel.com/go/docs"
                        target="_blank"
                        rel="noopener noreferrer"
                        className={buttonVariants({ variant: 'link', size: 'sm' })}
                    >
                        Framework documentation
                    </a>
                </footer>
            </div>
        </div>
    );
}
