import { Head, useForm } from '@inertiajs/react';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import Checkbox from '@/components/ui/Checkbox';
import Field from '@/components/ui/Field';
import Fieldset from '@/components/ui/Fieldset';
import Input from '@/components/ui/Input';
import PageHeader from '@/components/ui/PageHeader';
import Select from '@/components/ui/Select';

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
            <PageHeader title="Pengaturan Pembayaran" />

            <Card title="Gateway" className="mt-6 max-w-lg">
                <form
                    className="space-y-5"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.post('/settings/payments', { preserveScroll: true });
                    }}
                >
                    <Field label="Gateway default">
                        <Select
                            value={form.data.default_gateway}
                            onChange={(e) => form.setData('default_gateway', e.target.value)}
                        >
                            <option value="midtrans">Midtrans</option>
                            <option value="xendit">Xendit</option>
                        </Select>
                    </Field>

                    <Fieldset legend="Midtrans (Snap)" className="rounded-lg border border-slate-200 p-4 dark:border-slate-700">
                        <label className="flex items-center gap-2 text-sm text-slate-700 dark:text-slate-300">
                            <Checkbox
                                checked={form.data.midtrans_enabled}
                                onChange={(e) => form.setData('midtrans_enabled', e.target.checked)}
                            />
                            Aktifkan
                        </label>
                        <Field label="Server key">
                            <Input
                                placeholder="Server key"
                                value={form.data.midtrans_server_key}
                                onChange={(e) => form.setData('midtrans_server_key', e.target.value)}
                            />
                        </Field>
                        <label className="flex items-center gap-2 text-sm text-slate-700 dark:text-slate-300">
                            <Checkbox
                                checked={form.data.midtrans_production}
                                onChange={(e) => form.setData('midtrans_production', e.target.checked)}
                            />
                            Production
                        </label>
                    </Fieldset>

                    <Fieldset legend="Xendit" className="rounded-lg border border-slate-200 p-4 dark:border-slate-700">
                        <label className="flex items-center gap-2 text-sm text-slate-700 dark:text-slate-300">
                            <Checkbox
                                checked={form.data.xendit_enabled}
                                onChange={(e) => form.setData('xendit_enabled', e.target.checked)}
                            />
                            Aktifkan
                        </label>
                        <Field label="Secret key">
                            <Input
                                placeholder="Secret key"
                                value={form.data.xendit_secret_key}
                                onChange={(e) => form.setData('xendit_secret_key', e.target.value)}
                            />
                        </Field>
                        <label className="flex items-center gap-2 text-sm text-slate-700 dark:text-slate-300">
                            <Checkbox
                                checked={form.data.xendit_production}
                                onChange={(e) => form.setData('xendit_production', e.target.checked)}
                            />
                            Production
                        </label>
                    </Fieldset>

                    <Button type="submit" loading={form.processing}>
                        Simpan
                    </Button>
                </form>
            </Card>
        </>
    );
}