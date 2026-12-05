import { Head, router, useForm } from '@inertiajs/react';
import {
    ArrowRight,
    ArrowUp,
    BookOpen,
    ChevronDown,
    Compass,
    LogOut,
    MessageSquare,
    Moon,
    Orbit,
    PencilLine,
    Plus,
    Settings,
    Square,
} from 'lucide-react';
import { useEffect, useRef, useState } from 'react';

import { Brand } from '@/components/chat/Brand';
import { ConversationTitle } from '@/components/chat/ConversationTitle';
import { SidebarConversation } from '@/components/chat/SidebarConversation';
import {
    ideas,
    type ActiveConversation,
    type Conversation,
    type SearchTrace,
    type Turn,
} from '@/components/chat/conversations';
import { streamChat } from '@/components/chat/stream';
import { Transcript } from '@/components/chat/Transcript';
import { Button } from '@/components/ui/button';
import { Command, CommandEmpty, CommandGroup, CommandInput, CommandItem, CommandList } from '@/components/ui/command';
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import {
    DropdownMenu,
    DropdownMenuCheckboxItem,
    DropdownMenuContent,
    DropdownMenuGroup,
    DropdownMenuItem,
    DropdownMenuLabel,
    DropdownMenuRadioGroup,
    DropdownMenuRadioItem,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { InputGroup, InputGroupAddon, InputGroupButton, InputGroupTextarea } from '@/components/ui/input-group';
import {
    Sidebar,
    SidebarContent,
    SidebarFooter,
    SidebarGroup,
    SidebarGroupLabel,
    SidebarHeader,
    SidebarInset,
    SidebarMenu,
    SidebarProvider,
    SidebarTrigger,
    useSidebar,
} from '@/components/ui/sidebar';
import { TooltipProvider } from '@/components/ui/tooltip';
import { useDarkMode } from '@/hooks/use-dark-mode';

interface Props {
    email: string;
    enterToSend: boolean;
    approvedModels: { id: string; name: string }[];
    defaultModel: string;
    conversations: Conversation[];
    active: ActiveConversation | null;
}

const ideaIcons = [PencilLine, Compass, BookOpen];

export default function Chat(props: Props) {
    return (
        <div className="signal-theme">
            <TooltipProvider>
                <SidebarProvider>
                    <Workspace {...props} />
                </SidebarProvider>
            </TooltipProvider>
        </div>
    );
}

function Workspace({ email, enterToSend, approvedModels, defaultModel, conversations, active }: Props) {
    const { setOpenMobile } = useSidebar();
    const { dark, setDarkMode } = useDarkMode();
    const [draft, setDraft] = useState('');
    const [pendingMessage, setPendingMessage] = useState('');
    const pending = Boolean(pendingMessage);
    const [partial, setPartial] = useState('');
    const [trace, setTrace] = useState<SearchTrace[]>([]);
    const request = useRef<AbortController | null>(null);
    const [requestError, setRequestError] = useState('');
    const [stopped, setStopped] = useState(false);
    const [retryDraft, setRetryDraft] = useState('');
    const [saving, setSaving] = useState(false);
    const canStop = pending && !saving;
    const canRetry = !pending && Boolean(retryDraft) && draft === retryDraft;
    const [commandsOpen, setCommandsOpen] = useState(false);
    const [model, setModel] = useState(defaultModel);
    const selectedModel = approvedModels.find((option) => option.id === model);
    const [settingsOpen, setSettingsOpen] = useState(false);
    const settings = useForm({ enter_to_send: enterToSend });
    const composer = useRef<HTMLTextAreaElement>(null);
    const logout = useForm({});

    const activeId = active?.id;
    const title = conversations.find((conversation) => conversation.id === activeId)?.title;
    const titlesPending = conversations.some((conversation) => conversation.titlePending);
    const error = requestError;
    const turns: Turn[] = active?.turns ?? [];
    const displayedTurns: Turn[] = pending
        ? [...turns, { id: 'pending-user', role: 'user', text: pendingMessage }]
        : turns;
    if (pending && (partial || trace.length)) {
        displayedTurns.push({ id: 'pending-assistant', role: 'assistant', text: partial, trace });
    }

    useEffect(() => () => request.current?.abort(), []);

    useEffect(() => {
        if (!titlesPending || pending) return;

        let checks = 0;
        const interval = window.setInterval(() => {
            if (document.visibilityState !== 'visible') return;
            router.reload({ only: ['conversations'] });
            if (++checks === 40) window.clearInterval(interval);
        }, 3000);

        return () => window.clearInterval(interval);
    }, [titlesPending, pending, activeId]);

    useEffect(() => {
        function handleShortcut(event: KeyboardEvent) {
            if (
                event.key.toLowerCase() !== 'k' ||
                !(event.metaKey || event.ctrlKey) ||
                event.altKey ||
                event.shiftKey ||
                event.isComposing
            )
                return;
            event.preventDefault();
            if (!event.repeat) setCommandsOpen((open) => !open);
        }

        window.addEventListener('keydown', handleShortcut);
        return () => window.removeEventListener('keydown', handleShortcut);
    }, []);

    function openConversation(conversation?: Conversation) {
        if (pending) return;
        setOpenMobile(false);
        if (conversation?.id === activeId) return;
        router.get(conversation ? `/chat/${conversation.id}` : '/chat');
    }

    async function send() {
        const text = draft.trim();
        if (!text || request.current) return;

        const controller = new AbortController();
        request.current = controller;
        setRequestError('');
        setStopped(false);
        setRetryDraft('');
        setPartial('');
        setTrace([]);
        setPendingMessage(text);
        setDraft('');
        try {
            const id = await streamChat(
                { message: text, model, chat_id: activeId ?? 0, version: active?.version ?? 0 },
                controller.signal,
                (event) => {
                    if (event.type === 'tool') {
                        setPartial('');
                    } else if (event.type === 'trace') {
                        const { step } = event;
                        if (step.status === 'running') setPartial('');
                        setTrace((current) =>
                            current.some((item) => item.id === step.id)
                                ? current.map((item) => (item.id === step.id ? step : item))
                                : [...current, step],
                        );
                    } else if (event.type === 'text') {
                        setPartial((current) => current + event.text);
                    }
                },
            );
            setSaving(true);
            await new Promise<void>((resolve) => {
                router.get(
                    `/chat/${id}`,
                    {},
                    {
                        preserveState: true,
                        preserveScroll: true,
                        replace: activeId === id,
                        onFinish: () => resolve(),
                    },
                );
            });
        } catch (err) {
            setDraft(draft);
            setRetryDraft(draft);
            if (controller.signal.aborted) {
                setStopped(true);
            } else {
                setRequestError(err instanceof Error ? err.message : 'Could not send the message. Try again.');
            }
            window.requestAnimationFrame(() => composer.current?.focus());
        } finally {
            request.current = null;
            setSaving(false);
            setPendingMessage('');
            setPartial('');
            setTrace([]);
        }
    }

    return (
        <>
            <Head title={title ? `${title} | Signal` : 'Signal | Chat'} />
            <Sidebar className="signal-theme" collapsible="offcanvas">
                <SidebarHeader className="gap-5 p-4">
                    <Brand />
                    <Button className="h-10 w-full justify-start" onClick={() => openConversation()} disabled={pending}>
                        <Plus data-icon="inline-start" /> New conversation
                    </Button>
                </SidebarHeader>
                <SidebarContent>
                    <SidebarGroup className="px-4">
                        <SidebarGroupLabel>Conversations</SidebarGroupLabel>
                        <SidebarMenu>
                            {conversations.map((conversation) => (
                                <SidebarConversation
                                    key={conversation.id}
                                    id={conversation.id}
                                    title={conversation.title}
                                    activeId={activeId}
                                    disabled={pending}
                                    onOpen={() => openConversation(conversation)}
                                />
                            ))}
                        </SidebarMenu>
                    </SidebarGroup>
                </SidebarContent>
                <SidebarFooter className="border-t p-4">
                    <DropdownMenu>
                        <DropdownMenuTrigger
                            render={<Button variant="ghost" className="h-11 w-full justify-between" />}
                            aria-label="Account menu"
                        >
                            <span className="grid size-7 shrink-0 place-items-center rounded-full bg-accent text-accent-foreground">
                                {email.charAt(0).toUpperCase()}
                            </span>
                            <span className="min-w-0 flex-1 truncate text-left">{email}</span>
                            <ChevronDown />
                        </DropdownMenuTrigger>
                        <DropdownMenuContent align="end" side="top" className="signal-theme w-56">
                            <DropdownMenuGroup>
                                <DropdownMenuLabel>Account</DropdownMenuLabel>
                                <DropdownMenuItem
                                    disabled={pending}
                                    onClick={() => {
                                        setOpenMobile(false);
                                        settings.setData('enter_to_send', enterToSend);
                                        settings.clearErrors();
                                        setSettingsOpen(true);
                                    }}
                                >
                                    <Settings /> Settings
                                </DropdownMenuItem>
                                <DropdownMenuCheckboxItem checked={dark} onCheckedChange={setDarkMode}>
                                    <Moon /> Dark mode
                                </DropdownMenuCheckboxItem>
                                <DropdownMenuSeparator />
                                <DropdownMenuItem
                                    disabled={logout.processing || pending}
                                    onClick={() => logout.post('/logout')}
                                >
                                    <LogOut /> {logout.processing ? 'Signing out…' : 'Sign out'}
                                </DropdownMenuItem>
                            </DropdownMenuGroup>
                        </DropdownMenuContent>
                    </DropdownMenu>
                </SidebarFooter>
            </Sidebar>
            <SidebarInset className="h-dvh min-w-0 bg-background">
                <header className="flex min-h-15 shrink-0 items-center gap-3 border-b px-4 sm:px-7">
                    <SidebarTrigger className="size-9" />
                    {activeId !== undefined && title !== undefined ? (
                        <ConversationTitle key={activeId} id={activeId} title={title} disabled={pending} />
                    ) : (
                        <span className="min-w-0 flex-1 truncate text-sm font-medium">New conversation</span>
                    )}
                </header>

                {active || pending ? (
                    <>
                        <h1 className="sr-only">{title ?? 'New conversation'}</h1>
                        <Transcript
                            key={activeId ?? 'new'}
                            turns={displayedTurns}
                            pending={pending && !partial && !trace.length}
                            streaming={pending}
                        />
                    </>
                ) : (
                    <section className="flex min-h-0 flex-1 overflow-y-auto px-4 sm:px-8">
                        <div className="mx-auto flex w-full max-w-2xl flex-col gap-6 py-8 sm:my-auto sm:py-12">
                            <span className="grid size-12 place-items-center rounded-2xl bg-accent text-accent-foreground">
                                <Orbit aria-hidden="true" className="size-6" />
                            </span>
                            <div>
                                <h1 className="font-serif text-[clamp(2.75rem,6vw,5rem)] leading-[0.98] tracking-tight">
                                    Research a decision.
                                </h1>
                                <p className="mt-3 max-w-md text-sm leading-6 text-muted-foreground sm:text-base">
                                    Compare options, check a claim, or start with a technical question.
                                </p>
                            </div>
                            <ul className="grid gap-2 sm:grid-cols-3">
                                {ideas.map((idea, index) => {
                                    const Icon = ideaIcons[index];
                                    return (
                                        <li key={idea.title} className="min-w-0">
                                            <Button
                                                variant="outline"
                                                className="h-auto w-full justify-start gap-3 p-3 text-left whitespace-normal sm:flex-col sm:items-start sm:p-4"
                                                onClick={() => {
                                                    setDraft(idea.prompt);
                                                    composer.current?.focus();
                                                }}
                                            >
                                                <Icon data-icon="inline-start" />
                                                <span className="flex-1">
                                                    <span className="block">{idea.title}</span>
                                                    <span className="block text-xs leading-5 text-muted-foreground">
                                                        {idea.detail}
                                                    </span>
                                                </span>
                                                <ArrowRight className="sm:hidden" />
                                            </Button>
                                        </li>
                                    );
                                })}
                            </ul>
                        </div>
                    </section>
                )}

                <div className="shrink-0 px-4 pt-2 pb-[max(0.75rem,env(safe-area-inset-bottom))] sm:px-8">
                    <form
                        className="mx-auto max-w-2xl"
                        onSubmit={(event) => {
                            event.preventDefault();
                            void send();
                        }}
                    >
                        <InputGroup className="rounded-2xl bg-card shadow-sm">
                            <InputGroupTextarea
                                ref={composer}
                                aria-label="Message Signal"
                                placeholder={active ? 'Write a follow-up…' : 'Message Signal…'}
                                value={draft}
                                maxLength={4000}
                                className="max-h-32 min-h-14 overflow-y-auto px-4 pt-3 text-base"
                                readOnly={pending}
                                aria-invalid={Boolean(error)}
                                aria-describedby={error ? 'chat-message-error' : undefined}
                                onChange={(event) => {
                                    setDraft(event.target.value);
                                    setRequestError('');
                                    setStopped(false);
                                    setRetryDraft('');
                                }}
                                onKeyDown={(event) => {
                                    if (
                                        event.key !== 'Enter' ||
                                        event.nativeEvent.isComposing ||
                                        event.shiftKey ||
                                        event.altKey
                                    )
                                        return;
                                    if (!enterToSend && !event.metaKey && !event.ctrlKey) return;
                                    event.preventDefault();
                                    event.currentTarget.form?.requestSubmit();
                                }}
                            />
                            <InputGroupAddon align="block-end" className="justify-between px-3 pb-3">
                                <DropdownMenu>
                                    <DropdownMenuTrigger
                                        render={<Button variant="ghost" className="h-9" disabled={pending} />}
                                        aria-label={`Model: ${selectedModel?.name ?? model}`}
                                    >
                                        {selectedModel?.name ?? model} <ChevronDown data-icon="inline-end" />
                                    </DropdownMenuTrigger>
                                    <DropdownMenuContent align="start" className="signal-theme">
                                        <DropdownMenuGroup>
                                            <DropdownMenuLabel>Model</DropdownMenuLabel>
                                        </DropdownMenuGroup>
                                        <DropdownMenuRadioGroup value={model} onValueChange={setModel}>
                                            {approvedModels.map((option) => (
                                                <DropdownMenuRadioItem key={option.id} value={option.id}>
                                                    {option.name}
                                                </DropdownMenuRadioItem>
                                            ))}
                                        </DropdownMenuRadioGroup>
                                    </DropdownMenuContent>
                                </DropdownMenu>
                                {canStop ? (
                                    <InputGroupButton
                                        key="stop"
                                        type="button"
                                        variant="default"
                                        size="icon-sm"
                                        className="size-10"
                                        aria-label="Stop generating"
                                        onClick={() => request.current?.abort()}
                                    >
                                        <Square className="fill-current" />
                                    </InputGroupButton>
                                ) : (
                                    <InputGroupButton
                                        key="send"
                                        type="submit"
                                        variant="default"
                                        size={canRetry ? 'sm' : 'icon-sm'}
                                        className={canRetry ? 'h-10' : 'size-10'}
                                        aria-label={canRetry ? 'Retry message' : 'Send message'}
                                        disabled={!draft.trim() || pending}
                                    >
                                        {canRetry ? 'Retry' : <ArrowUp />}
                                    </InputGroupButton>
                                )}
                            </InputGroupAddon>
                        </InputGroup>
                        <p role="status" className={stopped ? 'mt-2 text-sm text-muted-foreground' : 'sr-only'}>
                            {stopped ? 'Generation stopped. You can edit or retry your message.' : ''}
                        </p>
                        <p
                            id="chat-message-error"
                            aria-live="polite"
                            className={error ? 'mt-2 text-sm text-destructive' : 'sr-only'}
                        >
                            {error}
                        </p>
                    </form>
                </div>
            </SidebarInset>
            <Dialog open={commandsOpen} onOpenChange={setCommandsOpen}>
                <DialogContent className="signal-theme gap-0 p-0" showCloseButton={false}>
                    <DialogHeader className="sr-only">
                        <DialogTitle>Command palette</DialogTitle>
                        <DialogDescription>Start a new conversation or open one from your history.</DialogDescription>
                    </DialogHeader>
                    <Command loop label="Workspace commands">
                        <CommandInput
                            aria-label="Search commands and conversations"
                            placeholder="Search commands and conversations…"
                        />
                        <CommandList>
                            <CommandEmpty>No matching commands or conversations.</CommandEmpty>
                            <CommandGroup heading="Actions">
                                <CommandItem
                                    onSelect={() => {
                                        openConversation();
                                        setCommandsOpen(false);
                                    }}
                                >
                                    <Plus /> New conversation
                                </CommandItem>
                            </CommandGroup>
                            <CommandGroup heading="Conversations">
                                {conversations.map((conversation) => (
                                    <CommandItem
                                        key={conversation.id}
                                        value={String(conversation.id)}
                                        keywords={[conversation.title]}
                                        onSelect={() => {
                                            openConversation(conversation);
                                            setCommandsOpen(false);
                                        }}
                                    >
                                        <MessageSquare /> <span className="truncate">{conversation.title}</span>
                                    </CommandItem>
                                ))}
                            </CommandGroup>
                        </CommandList>
                    </Command>
                </DialogContent>
            </Dialog>
            <Dialog open={settingsOpen} onOpenChange={setSettingsOpen}>
                <DialogContent className="signal-theme">
                    <DialogHeader>
                        <DialogTitle id="chat-settings-title">Settings</DialogTitle>
                        <DialogDescription>These preferences are saved to your account.</DialogDescription>
                    </DialogHeader>
                    <form
                        aria-labelledby="chat-settings-title"
                        className="grid gap-4"
                        onSubmit={(event) => {
                            event.preventDefault();
                            if (settings.processing) return;
                            settings.put('/chat/settings', {
                                preserveScroll: true,
                                onSuccess: () => setSettingsOpen(false),
                            });
                        }}
                    >
                        <label className="flex items-start gap-3 rounded-lg border p-4">
                            <input
                                type="checkbox"
                                name="enter_to_send"
                                checked={settings.data.enter_to_send}
                                disabled={settings.processing}
                                aria-describedby="enter-to-send-help"
                                aria-invalid={Boolean(settings.errors.enter_to_send)}
                                onChange={(event) => {
                                    settings.setData('enter_to_send', event.target.checked);
                                    settings.clearErrors('enter_to_send');
                                }}
                                className="mt-1 size-4 accent-primary"
                            />
                            <span>
                                <span className="block text-sm font-medium">Send with Enter</span>
                                <span id="enter-to-send-help" className="block text-sm text-muted-foreground">
                                    Shift + Enter always starts a new line. Use the send button at any time.
                                </span>
                            </span>
                        </label>
                        {settings.errors.enter_to_send && (
                            <p role="alert" className="text-sm text-destructive">
                                {settings.errors.enter_to_send}
                            </p>
                        )}
                        <Button type="submit" className="justify-self-end" disabled={settings.processing}>
                            {settings.processing ? 'Saving…' : 'Save changes'}
                        </Button>
                    </form>
                </DialogContent>
            </Dialog>
        </>
    );
}
