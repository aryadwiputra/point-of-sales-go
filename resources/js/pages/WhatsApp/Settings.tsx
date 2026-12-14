import { Head, useForm } from '@inertiajs/react';
import Badge from '@/components/ui/Badge';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import Checkbox from '@/components/ui/Checkbox';
import Field from '@/components/ui/Field';
import Input from '@/components/ui/Input';
import PageHeader from '@/components/ui/PageHeader';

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
            <PageHeader title="Pengaturan WhatsApp" />

            <div className="mt-6 max-w-md space-y-6">
                <Card title="Gateway">
                    <form
                        className="space-y-4"
                        onSubmit={(event) => {
                            event.preventDefault();
                            form.post('/settings/whatsapp', { preserveScroll: true });
                        }}
                    >
                        <Field label="URL service">
                            <Input
                                value={form.data.service_url}
                                onChange={(event) => form.setData('service_url', event.target.value)}
                            />
                        </Field>

                        <label className="flex items-center gap-2 text-sm text-slate-700 dark:text-slate-300">
                            <Checkbox
                                checked={form.data.enabled}
                                onChange={(event) => form.setData('enabled', event.target.checked)}
                            />
                            Aktifkan gateway
                        </label>

                        <Button type="submit" loading={form.processing}>
                            Simpan
                        </Button>
                    </form>
                </Card>

                <Card title="Status koneksi">
                    {status.connected ? (
                        <Badge tone="success">
                            Terhubung {status.phoneNumber ? `· ${status.phoneNumber}` : ''}
                        </Badge>
                    ) : (
                        <p className="text-sm text-danger-600 dark:text-danger-400">
                            {status.error ?? 'Belum terhubung.'}
                        </p>
                    )}

                    {status.qr && (
                        <img
                            src={status.qr}
                            alt="QR WhatsApp"
                            className="mt-3 w-40 rounded-lg border border-slate-200 dark:border-slate-700"
                        />
                    )}

                    <div className="mt-4 flex gap-2">
                        <Button
                            variant="secondary"
                            size="sm"
                            onClick={() => form.post('/settings/whatsapp/connect')}
                        >
                            Hubungkan
                        </Button>
                        <Button
                            variant="secondary"
                            size="sm"
                            onClick={() => form.post('/settings/whatsapp/disconnect')}
                        >
                            Putuskan
                        </Button>
                    </div>
                </Card>

                <Card title="Tes kirim">
                    <form
                        className="space-y-4"
                        onSubmit={(event) => {
                            event.preventDefault();
                            send.post('/settings/whatsapp/send', { preserveScroll: true });
                        }}
                    >
                        <Field label="Nomor">
                            <Input
                                placeholder="nomor (628...)"
                                value={send.data.target}
                                onChange={(event) => send.setData('target', event.target.value)}
                            />
                        </Field>
                        <Field label="Pesan">
                            <Input
                                value={send.data.message}
                                onChange={(event) => send.setData('message', event.target.value)}
                            />
                        </Field>
                        <Button type="submit" disabled={!send.data.target} loading={send.processing}>
                            Kirim
                        </Button>
                    </form>
                </Card>
            </div>
        </>
    );
}