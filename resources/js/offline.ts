export interface SyncLine {
    product_id: number;
    qty: number;
    price: number;
    note?: string | null;
}

export interface QueuedCheckout {
    client_uuid: string;
    lines: SyncLine[];
    payment_method: string;
    tendered: number;
    note?: string | null;
    order_type: string;
    customer_id?: number | null;
    use_credit?: boolean;
    manual_discount?: number;
}

const KEY = 'pos.pending_transactions';

export function readQueue(): QueuedCheckout[] {
    try {
        const raw = localStorage.getItem(KEY);
        if (!raw) return [];

        return JSON.parse(raw) as QueuedCheckout[];
    } catch {
        return [];
    }
}

function writeQueue(queue: QueuedCheckout[]) {
    try {
        localStorage.setItem(KEY, JSON.stringify(queue));
    } catch {
        // Storage full or unavailable: the queue degrades to in-memory only.
    }
}

export function enqueue(checkout: QueuedCheckout): QueuedCheckout[] {
    const queue = readQueue();
    queue.push(checkout);
    writeQueue(queue);

    return queue;
}

export function isOnline(): boolean {
    return navigator.onLine;
}

export function newClientUUID(): string {
    if (typeof crypto !== 'undefined' && crypto.randomUUID) {
        return crypto.randomUUID();
    }

    return `${Date.now()}-${Math.random().toString(36).slice(2)}`;
}

function xsrfToken(): string | null {
    const match = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]+)/);

    return match ? decodeURIComponent(match[1]) : null;
}

// flushQueue posts every queued checkout to the session sync endpoint. A
// transaction already applied server-side is returned unchanged (client_uuid
// is idempotent), so flushing is safe to repeat. It returns the number
// flushed and writes back the remainder.
export async function flushQueue(): Promise<number> {
    const queue = readQueue();
    if (queue.length === 0) return 0;

    let flushed = 0;
    const remaining: QueuedCheckout[] = [];

    for (const checkout of queue) {
        try {
            const headers: Record<string, string> = {
                'Content-Type': 'application/json',
                Accept: 'application/json',
            };
            const token = xsrfToken();
            if (token) headers['X-XSRF-TOKEN'] = token;

            const res = await fetch('/pos/sync', {
                method: 'POST',
                headers,
                body: JSON.stringify(checkout),
            });

            if (res.ok) {
                flushed += 1;
            } else {
                remaining.push(checkout);
            }
        } catch {
            remaining.push(checkout);
        }
    }

    writeQueue(remaining);

    return flushed;
}
