import { Link } from '@inertiajs/react';
import { Orbit } from 'lucide-react';

export function Brand() {
    return (
        <Link
            href="/"
            className="inline-flex w-fit items-center gap-2.5 rounded-md font-semibold tracking-tight focus-visible:outline-2 focus-visible:outline-offset-4"
        >
            <span className="grid size-8 place-items-center rounded-xl bg-primary text-primary-foreground">
                <Orbit aria-hidden="true" className="size-[18px]" />
            </span>
            Signal
        </Link>
    );
}
