import { Head, useForm } from '@inertiajs/react';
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
import { demoReply, examples, ideas, models, type Conversation, type Model, type Turn } from '@/components/chat/demo';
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
    SidebarMenuButton,
    SidebarMenuItem,
    SidebarProvider,
    SidebarTrigger,
    useSidebar,
} from '@/components/ui/sidebar';
import { TooltipProvider } from '@/components/ui/tooltip';
import { useDarkMode } from '@/hooks/use-dark-mode';

interface Props {
    email: string;
    enterToSend: boolean;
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

function Workspace({ email, enterToSend }: Props) {
    const { setOpenMobile } = useSidebar();
    const { dark, setDarkMode } = useDarkMode();
    const [conversations, setConversations] = useState(examples);
    const [activeId, setActiveId] = useState<string>();
    const [draft, setDraft] = useState('');
    const [commandsOpen, setCommandsOpen] = useState(false);
    const [model, setModel] = useState<Model>('Balanced');
    const [settingsOpen, setSettingsOpen] = useState(false);
    const settings = useForm({ enter_to_send: enterToSend });
    const [pendingIds, setPendingIds] = useState<string[]>([]);
    const timers = useRef(new Map<string, number>());
    const composer = useRef<HTMLTextAreaElement>(null);
    const nextMockId = useRef(0);
    const logout = useForm({});

    const active = conversations.find((conversation) => conversation.id === activeId);
    const pending = activeId !== undefined && pendingIds.includes(activeId);

    useEffect(() => {
        const responseTimers = timers.current;
        return () => responseTimers.forEach((timer) => window.clearTimeout(timer));
    }, []);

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
        setActiveId(conversation?.id);
        setDraft('');
        setOpenMobile(false);
    }

    function finishReply(id: string) {
        timers.current.delete(id);
        setPendingIds((ids) => ids.filter((pendingId) => pendingId !== id));
    }

    function send() {
        const text = draft.trim();
        if (!text || (activeId && timers.current.has(activeId))) return;

        const id = activeId ?? `chat-${++nextMockId.current}`;
        const turn: Turn = { id: `turn-${++nextMockId.current}`, role: 'user', text };
        const reply: Turn = {
            id: `turn-${++nextMockId.current}`,
            role: 'assistant',
            text: demoReply(text, model),
            model,
        };
        const title = text.replace(/\s+/g, ' ').slice(0, 52);
        setConversations((items) => {
            const existing = items.find((item) => item.id === id);
            const conversation = existing
                ? { ...existing, turns: [...existing.turns, turn] }
                : { id, title, turns: [turn] };
            return [conversation, ...items.filter((item) => item.id !== id)];
        });
        setActiveId(id);
        setDraft('');
        setPendingIds((ids) => [...ids, id]);

        timers.current.set(
            id,
            window.setTimeout(() => {
                setConversations((items) =>
                    items.map((item) => (item.id === id ? { ...item, turns: [...item.turns, reply] } : item)),
                );
                finishReply(id);
            }, 750),
        );
    }

    function stop() {
        if (!activeId) return;
        window.clearTimeout(timers.current.get(activeId));
        finishReply(activeId);
    }

    return (
        <>
            <Head title={active ? `${active.title} | Signal` : 'Signal | Chat'} />
            <Sidebar className="signal-theme" collapsible="offcanvas">
                <SidebarHeader className="gap-5 p-4">
                    <Brand />
                    <Button className="h-10 w-full justify-start" onClick={() => openConversation()}>
                        <Plus data-icon="inline-start" /> New conversation
                    </Button>
                </SidebarHeader>
                <SidebarContent>
                    <SidebarGroup className="px-4">
                        <SidebarGroupLabel>Conversations</SidebarGroupLabel>
                        <SidebarMenu>
                            {conversations.map((conversation) => (
                                <SidebarMenuItem key={conversation.id}>
                                    <SidebarMenuButton
                                        isActive={conversation.id === activeId}
                                        aria-current={conversation.id === activeId ? 'true' : undefined}
                                        className="h-10"
                                        onClick={() => openConversation(conversation)}
                                    >
                                        <MessageSquare aria-hidden="true" />
                                        <span>{conversation.title}</span>
                                    </SidebarMenuButton>
                                </SidebarMenuItem>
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
                                <DropdownMenuItem disabled={logout.processing} onClick={() => logout.post('/logout')}>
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
                    <span className="min-w-0 flex-1 truncate text-sm font-medium">
                        {active?.title ?? 'New conversation'}
                    </span>
                    <span className="rounded-full bg-accent px-3 py-1 text-xs font-medium text-accent-foreground">
                        Demo mode
                    </span>
                </header>

                {active ? (
                    <>
                        <h1 className="sr-only">{active.title}</h1>
                        <Transcript key={active.id} turns={active.turns} pending={pending} />
                    </>
                ) : (
                    <section className="flex min-h-0 flex-1 overflow-y-auto px-4 sm:px-8">
                        <div className="mx-auto flex w-full max-w-2xl flex-col gap-6 py-8 sm:my-auto sm:py-12">
                            <span className="grid size-12 place-items-center rounded-2xl bg-accent text-accent-foreground">
                                <Orbit aria-hidden="true" className="size-6" />
                            </span>
                            <div>
                                <h1 className="font-serif text-[clamp(2.75rem,6vw,5rem)] leading-[0.98] tracking-tight">
                                    Follow a thought.
                                </h1>
                                <p className="mt-3 max-w-md text-sm leading-6 text-muted-foreground sm:text-base">
                                    Start with a question, an idea, or something you need to untangle.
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
                            send();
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
                                onChange={(event) => setDraft(event.target.value)}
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
                                        render={<Button variant="ghost" className="h-9" />}
                                        aria-label={`Model: ${model}`}
                                    >
                                        {model} <ChevronDown data-icon="inline-end" />
                                    </DropdownMenuTrigger>
                                    <DropdownMenuContent align="start" className="signal-theme">
                                        <DropdownMenuGroup>
                                            <DropdownMenuLabel>Demo model</DropdownMenuLabel>
                                        </DropdownMenuGroup>
                                        <DropdownMenuRadioGroup
                                            value={model}
                                            onValueChange={(value) => {
                                                const selection = models.find((option) => option === value);
                                                if (selection) setModel(selection);
                                            }}
                                        >
                                            {models.map((option) => (
                                                <DropdownMenuRadioItem key={option} value={option}>
                                                    {option}
                                                </DropdownMenuRadioItem>
                                            ))}
                                        </DropdownMenuRadioGroup>
                                    </DropdownMenuContent>
                                </DropdownMenu>
                                {pending ? (
                                    <InputGroupButton
                                        type="button"
                                        variant="outline"
                                        size="icon-sm"
                                        className="size-10"
                                        aria-label="Stop demo reply"
                                        onClick={stop}
                                    >
                                        <Square />
                                    </InputGroupButton>
                                ) : (
                                    <InputGroupButton
                                        type="submit"
                                        variant="default"
                                        size="icon-sm"
                                        className="size-10"
                                        aria-label="Send message"
                                        disabled={!draft.trim()}
                                    >
                                        <ArrowUp />
                                    </InputGroupButton>
                                )}
                            </InputGroupAddon>
                        </InputGroup>
                        <p className="mt-2 text-center text-xs text-muted-foreground">
                            Replies are simulated. Chats reset when you reload.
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
                                        value={conversation.id}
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
