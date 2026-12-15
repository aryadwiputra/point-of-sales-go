import { Head, useForm } from '@inertiajs/react';
import Badge from '@/components/ui/Badge';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import Checkbox from '@/components/ui/Checkbox';
import Field from '@/components/ui/Field';
import Input from '@/components/ui/Input';
import PageHeader from '@/components/ui/PageHeader';
import Select from '@/components/ui/Select';

interface PrinterSettings {
    auto_print: boolean;
    paper_size: string;
    mode: string;
    host: string;
    port: number;
}

interface Props {
    settings: PrinterSettings;
}

export default function PrinterSettings({ settings }: Props) {
    const form = useForm({
        auto_print: settings.auto_print,
        paper_size: settings.paper_size,
        mode: settings.mode,
        host: settings.host,
        port: settings.port,
    });

    return (
        <>
            <Head title="Pengaturan Printer" />
            <PageHeader title="Pengaturan Printer" />

            <div className="mt-6 max-w-md space-y-6">
                <Card title="Printer termal">
                    <form
                        className="space-y-4"
                        onSubmit={(event) => {
                            event.preventDefault();
                            form.post('/settings/printer', { preserveScroll: true });
                        }}
                    >
                        <label className="flex items-center gap-2 text-sm text-slate-700 dark:text-slate-300">
                            <Checkbox
                                checked={form.data.auto_print}
                                onChange={(event) => form.setData('auto_print', event.target.checked)}
                            />
                            Auto-print struk setelah transaksi
                        </label>

                        <Field label="Ukuran kertas">
                            <Select
                                value={form.data.paper_size}
                                onChange={(event) => form.setData('paper_size', event.target.value)}
                            >
                                <option value="80mm">80mm</option>
                                <option value="58mm">58mm</option>
                            </Select>
                        </Field>

                        <Field label="Mode printer">
                            <Select
                                value={form.data.mode}
                                onChange={(event) => form.setData('mode', event.target.value)}
                            >
                                <option value="usb">USB (WebUSB, browser Chromium)</option>
                                <option value="network">Network (TCP/IP)</option>
                            </Select>
                        </Field>

                        {form.data.mode === 'network' && (
                            <>
                                <Field label="Host printer">
                                    <Input
                                        value={form.data.host}
                                        onChange={(event) => form.setData('host', event.target.value)}
                                        placeholder="192.168.1.100"
                                    />
                                </Field>
                                <Field label="Port">
                                    <Input
                                        type="number"
                                        value={String(form.data.port)}
                                        onChange={(event) => form.setData('port', Number(event.target.value) || 9100)}
                                    />
                                </Field>
                            </>
                        )}

                        {form.data.mode !== 'network' && (
                            <p className="text-sm text-slate-500 dark:text-slate-400">
                                Mode USB dicetak dari browser (WebUSB, Chromium). Network memakai socket TCP ke
                                host/port printer.
                            </p>
                        )}

                        <div className="flex items-center gap-2">
                            <Button type="submit" loading={form.processing}>
                                Simpan
                            </Button>
                            <Badge tone={settings.mode === 'network' ? 'success' : 'slate'}>
                                mode aktif: {settings.mode}
                            </Badge>
                        </div>
                    </form>
                </Card>
            </div>
        </>
    );
}