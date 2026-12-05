import { useForm } from '@inertiajs/react';
import { Ellipsis, PencilLine, Trash2 } from 'lucide-react';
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
import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogClose,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from '@/components/ui/dialog';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuGroup,
    DropdownMenuItem,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Input } from '@/components/ui/input';

export function ConversationActions({ id, title, disabled }: { id: number; title: string; disabled: boolean }) {
    const [action, setAction] = useState<'rename' | 'delete' | null>(null);
    const rename = useForm({ title });
    const deletion = useForm({ confirmation: '' });
    const titleInput = useRef<HTMLInputElement>(null);
    const menu = useRef<HTMLButtonElement>(null);
    const path = `/chat/${id}`;

    return (
        <>
            <DropdownMenu>
                <DropdownMenuTrigger
                    ref={menu}
                    render={<Button variant="ghost" size="icon" />}
                    aria-label="Conversation actions"
                    disabled={disabled || rename.processing || deletion.processing}
                >
                    <Ellipsis />
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end" className="signal-theme">
                    <DropdownMenuGroup>
                        <DropdownMenuItem
                            onClick={() => {
                                rename.setData('title', title);
                                rename.clearErrors();
                                setAction('rename');
                            }}
                        >
                            <PencilLine /> Rename
                        </DropdownMenuItem>
                        <DropdownMenuItem
                            variant="destructive"
                            onClick={() => {
                                deletion.resetAndClearErrors();
                                setAction('delete');
                            }}
                        >
                            <Trash2 /> Delete
                        </DropdownMenuItem>
                    </DropdownMenuGroup>
                </DropdownMenuContent>
            </DropdownMenu>

            <Dialog open={action === 'rename'} onOpenChange={(open) => !open && !rename.processing && setAction(null)}>
                <DialogContent className="signal-theme" initialFocus={titleInput} finalFocus={menu}>
                    <DialogHeader>
                        <DialogTitle>Rename conversation</DialogTitle>
                        <DialogDescription>The new name appears in your conversation list.</DialogDescription>
                    </DialogHeader>
                    <form
                        className="grid gap-4"
                        onSubmit={(event) => {
                            event.preventDefault();
                            if (rename.processing || !rename.data.title.trim()) return;
                            rename.patch(path, {
                                preserveScroll: true,
                                onSuccess: () => setAction(null),
                            });
                        }}
                    >
                        <div className="grid gap-1.5">
                            <label htmlFor="chat-title" className="text-sm font-medium">
                                Name
                            </label>
                            <Input
                                id="chat-title"
                                name="title"
                                ref={titleInput}
                                value={rename.data.title}
                                onChange={(event) => {
                                    rename.setData('title', event.target.value);
                                    rename.clearErrors();
                                }}
                                maxLength={80}
                                required
                                readOnly={rename.processing}
                                aria-invalid={Boolean(rename.errors.title)}
                                aria-describedby={rename.errors.title ? 'chat-title-error' : undefined}
                            />
                            {rename.errors.title && (
                                <p id="chat-title-error" role="alert" className="text-destructive">
                                    {rename.errors.title}
                                </p>
                            )}
                        </div>
                        <DialogFooter>
                            <DialogClose render={<Button variant="outline" />} disabled={rename.processing}>
                                Cancel
                            </DialogClose>
                            <Button type="submit" disabled={rename.processing || !rename.data.title.trim()}>
                                {rename.processing ? 'Saving…' : 'Rename'}
                            </Button>
                        </DialogFooter>
                    </form>
                </DialogContent>
            </Dialog>

            <AlertDialog
                open={action === 'delete'}
                onOpenChange={(open) => !open && !deletion.processing && setAction(null)}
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
                            deletion.delete(path, {
                                preserveState: 'errors',
                                onSuccess: () => setAction(null),
                            });
                        }}
                    >
                        <div className="grid gap-1.5">
                            <label htmlFor="chat-delete-confirmation" className="text-sm font-medium">
                                Type <code>delete</code> to confirm
                            </label>
                            <Input
                                id="chat-delete-confirmation"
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
                                aria-describedby={deletion.errors.confirmation ? 'chat-delete-error' : undefined}
                            />
                            {deletion.errors.confirmation && (
                                <p id="chat-delete-error" role="alert" className="text-destructive">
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
        </>
    );
}
