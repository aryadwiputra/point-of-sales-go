import { Head, useForm } from '@inertiajs/react';

interface Settings {
    service_url: string;
    enabled: boolean;
}

interface Status {
    connected: boolean;
    phoneNumber?: string;
    qr?: string;
    error?: string;
}

interface Props {
    settings: Settings;
    status: Status;
}

export default function SettingsPage({ settings, status }: Props) {
    const form = useForm({ service_url: settings.service_url, enabled: settings.enabled });
    const send = useForm({ target: '', message: 'Tes WhatsApp' });

    return (
        <>
            <Head title="Pengaturan WhatsApp" />
            <div className="p-6">
                <h1 className="text-xl font-medium">Pengaturan WhatsApp</h1>

                <form
                    className="mt-4 max-w-md space-y-3"
                    onSubmit={(event) => {
                        event.preventDefault();
                        form.post('/settings/whatsapp', { preserveScroll: true });
                    }}
                >
                    <label className="block text-xs">
                        URL service
                        <input
                            type="text"
                            className="mt-1 w-full rounded border p-2 text-sm"
                            value={form.data.service_url}
                            onChange={(event) => form.setData('service_url', event.target.value)}
                        />
                    </label>

                    <label className="flex items-center gap-2 text-xs">
                        <input
                            type="checkbox"
                            checked={form.data.enabled}
                            onChange={(event) => form.setData('enabled', event.target.checked)}
                        />
                        Aktifkan gateway
                    </label>

                    <div className="flex gap-2">
                        <button
                            type="submit"
                            disabled={form.processing}
                            className="rounded border px-3 py-1.5 text-sm disabled:opacity-50"
                        >
                            Simpan
                        </button>
                    </div>
                </form>

                <div className="mt-6 max-w-md rounded-lg border p-4 text-sm">
                    <div className="font-medium">Status koneksi</div>
                    {status.connected ? (
                        <p className="mt-1 text-green-700">
                            Terhubung {status.phoneNumber ? `· ${status.phoneNumber}` : ''}
                        </p>
                    ) : (
                        <p className="mt-1 text-red-600">
                            {status.error ?? 'Belum terhubung.'}
                        </p>
                    )}

                    {status.qr && (
                        <img src={status.qr} alt="QR WhatsApp" className="mt-2 w-40 rounded" />
                    )}

                    <div className="mt-3 flex gap-2">
                        <button
                            type="button"
                            className="rounded border px-3 py-1.5 text-sm"
                            onClick={() => form.post('/settings/whatsapp/connect')}
                        >
                            Hubungkan
                        </button>
                        <button
                            type="button"
                            className="rounded border px-3 py-1.5 text-sm"
                            onClick={() => form.post('/settings/whatsapp/disconnect')}
                        >
                            Putuskan
                        </button>
                    </div>
                </div>

                <form
                    className="mt-6 max-w-md space-y-3 rounded-lg border p-4"
                    onSubmit={(event) => {
                        event.preventDefault();
                        send.post('/settings/whatsapp/send', { preserveScroll: true });
                    }}
                >
                    <div className="font-medium text-sm">Tes kirim</div>
                    <input
                        type="text"
                        placeholder="nomor (628...)"
                        className="w-full rounded border p-2 text-sm"
                        value={send.data.target}
                        onChange={(event) => send.setData('target', event.target.value)}
                    />
                    <input
                        type="text"
                        className="w-full rounded border p-2 text-sm"
                        value={send.data.message}
                        onChange={(event) => send.setData('message', event.target.value)}
                    />
                    <button
                        type="submit"
                        disabled={send.processing || !send.data.target}
                        className="rounded border px-3 py-1.5 text-sm disabled:opacity-50"
                    >
                        Kirim
                    </button>
                </form>
            </div>
        </>
    );
}
