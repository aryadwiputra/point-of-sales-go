import { Head, useForm } from '@inertiajs/react';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import Field from '@/components/ui/Field';
import Input from '@/components/ui/Input';

export default function Register() {
    const { data, setData, post, processing, errors } = useForm({
        name: '',
        email: '',
        tenant_name: '',
        password: '',
    });

    return (
        <>
            <Head title="Register" />
            <div className="flex min-h-screen items-center justify-center p-6">
                <Card title="Register your business" className="w-full max-w-sm">
                    <form
                        className="space-y-4"
                        onSubmit={(e) => {
                            e.preventDefault();
                            post('/register');
                        }}
                    >
                        <Field label="Business name" error={errors.tenant_name}>
                            <Input
                                value={data.tenant_name}
                                onChange={(e) => setData('tenant_name', e.target.value)}
                            />
                        </Field>

                        <Field label="Your name" error={errors.name}>
                            <Input
                                value={data.name}
                                onChange={(e) => setData('name', e.target.value)}
                            />
                        </Field>

                        <Field label="Email" error={errors.email}>
                            <Input
                                type="email"
                                value={data.email}
                                onChange={(e) => setData('email', e.target.value)}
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
                            Register
                        </Button>
                    </form>
                </Card>
            </div>
        </>
    );
}