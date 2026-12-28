import { useEffect } from 'react';
import { usePage } from '@inertiajs/react';
import type { SharedData } from '@/types';

// usePageTitle sets the document title to title and the app's name.
export function usePageTitle(title?: string) {
    const page = usePage<SharedData>();
    const appName = page.props.app || 'Velocity App';

    useEffect(() => {
        document.title = title ? `${title} - ${appName}` : appName;
    }, [title, appName]);
}
