import { useForm } from '@inertiajs/react';
import { Ellipsis, Trash2 } from 'lucide-react';
import { useRef, useState } from 'react';

import {
    AlertDialog,
    AlertDialogAction,
    AlertDialogCancel,
    AlertDialogContent,
    AlertDialogDescription,
    AlertDialogFooter,
    AlertDialogHeader,
    AlertDialogTitle,
} from '@/components/ui/alert-dialog';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuGroup,
    DropdownMenuItem,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Input } from '@/components/ui/input';
import { SidebarMenuAction, SidebarMenuButton, SidebarMenuItem } from '@/components/ui/sidebar';
import { toast } from '@/components/ui/toast';

export function SidebarConversation({
    id,
    title,
    activeId,
    disabled,
    onOpen,
}: {
    id: number;
    title: string;
    activeId: number | undefined;
    disabled: boolean;
    onOpen: () => void;
}) {
    const [confirmingDelete, setConfirmingDelete] = useState(false);
    const deletion = useForm({ confirmation: '', return_chat_id: 0 });
    const menu = useRef<HTMLButtonElement>(null);
    const path = `/chat/${id}`;
    const active = activeId === id;

    return (
        <SidebarMenuItem>
            <SidebarMenuButton
                disabled={disabled}
                isActive={active}
                aria-current={active ? 'page' : undefined}
                className="h-10 group-has-data-[sidebar=menu-action]/menu-item:pr-10"
                onClick={onOpen}
            >
                <span>{title}</span>
            </SidebarMenuButton>
            <DropdownMenu>
                <DropdownMenuTrigger
                    ref={menu}
                    render={
                        <SidebarMenuAction className="top-1 right-1 size-8 peer-data-[size=default]/menu-button:top-1" />
                    }
                    aria-label={`Actions for ${title}`}
                    disabled={disabled || deletion.processing}
                >
                    <Ellipsis />
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end" className="signal-theme">
                    <DropdownMenuGroup>
                        <DropdownMenuItem
                            variant="destructive"
                            onClick={() => {
                                deletion.resetAndClearErrors();
                                setConfirmingDelete(true);
                            }}
                        >
                            <Trash2 /> Delete
                        </DropdownMenuItem>
                    </DropdownMenuGroup>
                </DropdownMenuContent>
            </DropdownMenu>
            <AlertDialog
                open={confirmingDelete}
                onOpenChange={(open) => !open && !deletion.processing && setConfirmingDelete(false)}
            >
                <AlertDialogContent className="signal-theme" finalFocus={menu}>
                    <AlertDialogHeader>
                        <AlertDialogTitle>Delete conversation?</AlertDialogTitle>
                        <AlertDialogDescription>
                            “{title}” and its messages will be permanently deleted.
                        </AlertDialogDescription>
                    </AlertDialogHeader>
                    <form
                        className="grid gap-4"
                        onSubmit={(event) => {
                            event.preventDefault();
                            if (deletion.processing || deletion.data.confirmation !== 'delete') return;
                            deletion.transform(({ confirmation }) => ({ confirmation, return_chat_id: activeId ?? 0 }));
                            deletion.delete(path, {
                                preserveState: active ? 'errors' : true,
                                preserveScroll: true,
                                onSuccess: () => {
                                    setConfirmingDelete(false);
                                    toast.add({ title: 'Conversation deleted', type: 'success' });
                                },
                            });
                        }}
                    >
                        <div className="grid gap-1.5">
                            <label htmlFor={`chat-delete-confirmation-${id}`} className="text-sm font-medium">
                                Type <code>delete</code> to confirm
                            </label>
                            <Input
                                id={`chat-delete-confirmation-${id}`}
                                name="confirmation"
                                value={deletion.data.confirmation}
                                onChange={(event) => {
                                    deletion.setData('confirmation', event.target.value);
                                    deletion.clearErrors();
                                }}
                                readOnly={deletion.processing}
                                autoComplete="off"
                                autoCapitalize="none"
                                spellCheck={false}
                                aria-invalid={Boolean(deletion.errors.confirmation)}
                                aria-describedby={deletion.errors.confirmation ? `chat-delete-error-${id}` : undefined}
                            />
                            {deletion.errors.confirmation && (
                                <p id={`chat-delete-error-${id}`} role="alert" className="text-destructive">
                                    {deletion.errors.confirmation}
                                </p>
                            )}
                        </div>
                        <AlertDialogFooter>
                            <AlertDialogCancel disabled={deletion.processing}>Cancel</AlertDialogCancel>
                            <AlertDialogAction
                                type="submit"
                                variant="destructive"
                                disabled={deletion.processing || deletion.data.confirmation !== 'delete'}
                            >
                                {deletion.processing ? 'Deleting…' : 'Delete conversation'}
                            </AlertDialogAction>
                        </AlertDialogFooter>
                    </form>
                </AlertDialogContent>
            </AlertDialog>
        </SidebarMenuItem>
    );
}
