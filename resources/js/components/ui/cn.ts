import { twMerge } from 'tailwind-merge';

// cn joins class values and merges Tailwind utilities (later wins).
export function cn(...values: Array<string | false | null | undefined>) {
    return twMerge(values.filter(Boolean).join(' '));
}