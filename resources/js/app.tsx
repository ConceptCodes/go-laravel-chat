import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

import { Toaster } from '@/components/ui/toast';

void createInertiaApp({
    serverHead: true,
    withApp: (app) => <Toaster>{app}</Toaster>,
    progress: {
        color: '#F53003',
    },
});
