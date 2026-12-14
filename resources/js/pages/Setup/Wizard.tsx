import { Head, useForm } from '@inertiajs/react';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import Field from '@/components/ui/Field';
import Input from '@/components/ui/Input';

export default function Wizard() {
    const { data, setData, post, processing, errors } = useForm({
        tenant_name: '',
        user_name: '',
        user_email: '',
        password: '',
    });

    return (
        <>
            <Head title="Setup" />
            <div className="flex min-h-screen items-center justify-center p-6">
                <Card
                    title="Set up your business"
                    description="Satu langkah: buat tenant dan admin pertama."
                    className="w-full max-w-sm"
                >
                    <form
                        className="space-y-4"
                        onSubmit={(e) => {
                            e.preventDefault();
                            post('/setup');
                        }}
                    >
                        <Field label="Business name" error={errors.tenant_name}>
                            <Input
                                value={data.tenant_name}
                                onChange={(e) => setData('tenant_name', e.target.value)}
                            />
                        </Field>

                        <Field label="Admin name" error={errors.user_name}>
                            <Input
                                value={data.user_name}
                                onChange={(e) => setData('user_name', e.target.value)}
                            />
                        </Field>

                        <Field label="Admin email" error={errors.user_email}>
                            <Input
                                type="email"
                                value={data.user_email}
                                onChange={(e) => setData('user_email', e.target.value)}
                            />
                        </Field>

                        <Field label="Password" error={errors.password}>
                            <Input
                                type="password"
                                value={data.password}
                                onChange={(e) => setData('password', e.target.value)}
                            />
                        </Field>

                        <Button type="submit" loading={processing} fullWidth>
                            Complete setup
                        </Button>
                    </form>
                </Card>
            </div>
        </>
    );
}