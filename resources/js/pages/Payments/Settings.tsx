import { Head, useForm } from '@inertiajs/react';

interface Setting {
    id: number;
    default_gateway: string;
    midtrans_enabled: boolean;
    midtrans_server_key: string | null;
    midtrans_production: boolean;
    xendit_enabled: boolean;
    xendit_secret_key: string | null;
    xendit_production: boolean;
}

interface Props {
    setting: Setting;
}

export default function Settings({ setting }: Props) {
    const form = useForm({
        default_gateway: setting.default_gateway,
        midtrans_enabled: setting.midtrans_enabled,
        midtrans_server_key: setting.midtrans_server_key ?? '',
        midtrans_production: setting.midtrans_production,
        xendit_enabled: setting.xendit_enabled,
        xendit_secret_key: setting.xendit_secret_key ?? '',
        xendit_production: setting.xendit_production,
    });

    return (
        <>
            <Head title="Pengaturan Pembayaran" />
            <div className="mx-auto max-w-lg p-6">
                <h1 className="text-xl font-medium">Pengaturan Pembayaran</h1>

                <form
                    className="mt-4 space-y-3"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.post('/settings/payments', { preserveScroll: true });
                    }}
                >
                    <div>
                        <label className="block text-sm font-medium">Gateway default</label>
                        <select
                            className="mt-1 w-full rounded border dark:border-zinc-700 px-2 py-1 text-sm"
                            value={form.data.default_gateway}
                            onChange={(e) => form.setData('default_gateway', e.target.value)}
                        >
                            <option value="midtrans">Midtrans</option>
                            <option value="xendit">Xendit</option>
                        </select>
                    </div>

                    <fieldset className="rounded border dark:border-zinc-700 p-3">
                        <legend className="px-1 text-sm font-medium">Midtrans (Snap)</legend>
                        <label className="mt-2 flex items-center gap-2 text-sm">
                            <input
                                type="checkbox"
                                checked={form.data.midtrans_enabled}
                                onChange={(e) => form.setData('midtrans_enabled', e.target.checked)}
                            />
                            Aktifkan
                        </label>
                        <input
                            className="mt-2 w-full rounded border dark:border-zinc-700 px-2 py-1 text-sm"
                            placeholder="Server key"
                            value={form.data.midtrans_server_key}
                            onChange={(e) => form.setData('midtrans_server_key', e.target.value)}
                        />
                        <label className="mt-2 flex items-center gap-2 text-sm">
                            <input
                                type="checkbox"
                                checked={form.data.midtrans_production}
                                onChange={(e) => form.setData('midtrans_production', e.target.checked)}
                            />
                            Production
                        </label>
                    </fieldset>

                    <fieldset className="rounded border dark:border-zinc-700 p-3">
                        <legend className="px-1 text-sm font-medium">Xendit</legend>
                        <label className="mt-2 flex items-center gap-2 text-sm">
                            <input
                                type="checkbox"
                                checked={form.data.xendit_enabled}
                                onChange={(e) => form.setData('xendit_enabled', e.target.checked)}
                            />
                            Aktifkan
                        </label>
                        <input
                            className="mt-2 w-full rounded border dark:border-zinc-700 px-2 py-1 text-sm"
                            placeholder="Secret key"
                            value={form.data.xendit_secret_key}
                            onChange={(e) => form.setData('xendit_secret_key', e.target.value)}
                        />
                        <label className="mt-2 flex items-center gap-2 text-sm">
                            <input
                                type="checkbox"
                                checked={form.data.xendit_production}
                                onChange={(e) => form.setData('xendit_production', e.target.checked)}
                            />
                            Production
                        </label>
                    </fieldset>

                    <button
                        type="submit"
                        className="rounded-lg bg-zinc-900 px-3 py-2 text-sm text-white"
                    >
                        Simpan
                    </button>
                </form>
            </div>
        </>
    );
}
