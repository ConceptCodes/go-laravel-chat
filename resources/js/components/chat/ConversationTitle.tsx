import { useForm } from '@inertiajs/react';
import { Check, X } from 'lucide-react';
import { useRef, useState } from 'react';

import { Button } from '@/components/ui/button';
import { Editable, EditableArea, EditableInput, EditableLabel, EditableTrigger } from '@/components/ui/editable';

export function ConversationTitle({ id, title, disabled }: { id: number; title: string; disabled: boolean }) {
    const [editing, setEditing] = useState(false);
    const rename = useForm({ title });
    const trigger = useRef<HTMLButtonElement>(null);

    function finishEditing() {
        setEditing(false);
        window.requestAnimationFrame(() => trigger.current?.focus());
    }

    function saveTitle() {
        const nextTitle = rename.data.title.trim();
        if (!nextTitle || disabled || rename.processing) return;
        if (nextTitle === title) {
            finishEditing();
            return;
        }

        rename.transform(() => ({ title: nextTitle }));
        rename.patch(`/chat/${id}`, {
            preserveScroll: true,
            onSuccess: finishEditing,
        });
    }

    return (
        <Editable
            value={editing ? rename.data.title : title}
            onValueChange={(value) => {
                rename.setData('title', value);
                rename.clearErrors();
            }}
            editing={editing}
            disabled={disabled}
            invalid={Boolean(rename.errors.title)}
            onEdit={() => {
                rename.setData('title', title);
                rename.clearErrors();
                setEditing(true);
            }}
            onCancel={finishEditing}
            className="min-w-0 flex-1"
        >
            <EditableLabel className="sr-only">Conversation name</EditableLabel>
            <EditableTrigger
                ref={trigger}
                disabled={disabled}
                title="Rename conversation"
                aria-label={`Rename conversation: ${title}`}
                className="max-w-full cursor-text truncate rounded-md px-2 py-1.5 text-left text-sm font-medium outline-none hover:bg-muted focus-visible:ring-2 focus-visible:ring-ring"
            >
                {title}
            </EditableTrigger>
            {editing && (
                <>
                    <div className="flex min-w-0 max-w-md items-center gap-1">
                        <EditableArea className="min-w-0 flex-1">
                            <EditableInput
                                maxLength={80}
                                readOnly={rename.processing}
                                aria-describedby={rename.errors.title ? 'chat-title-error' : undefined}
                                className="h-9 px-2"
                                onBlur={(event) => event.preventDefault()}
                                onKeyDown={(event) => {
                                    if (event.key !== 'Enter') return;
                                    event.preventDefault();
                                    if (!event.nativeEvent.isComposing && event.keyCode !== 229) saveTitle();
                                }}
                            />
                        </EditableArea>
                        <Button
                            type="button"
                            variant="ghost"
                            size="icon-sm"
                            aria-label="Save title"
                            onClick={saveTitle}
                            disabled={disabled || rename.processing || !rename.data.title.trim()}
                        >
                            <Check />
                        </Button>
                        <Button
                            type="button"
                            variant="ghost"
                            size="icon-sm"
                            aria-label="Cancel rename"
                            onClick={finishEditing}
                            disabled={rename.processing}
                        >
                            <X />
                        </Button>
                    </div>
                    {rename.errors.title && (
                        <p id="chat-title-error" role="alert" className="px-2 text-xs text-destructive">
                            {rename.errors.title}
                        </p>
                    )}
                </>
            )}
        </Editable>
    );
}
