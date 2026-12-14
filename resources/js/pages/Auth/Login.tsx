import { Head, useForm } from '@inertiajs/react';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import Field from '@/components/ui/Field';
import Input from '@/components/ui/Input';

export default function Login() {
    const { data, setData, post, processing, errors } = useForm({
        email: '',
        password: '',
        remember: false,
    });

    return (
        <>
            <Head title="Log in" />
            <div className="flex min-h-screen items-center justify-center p-6">
                <Card title="Log in" className="w-full max-w-sm">
                    <form
                        className="space-y-4"
                        onSubmit={(e) => {
                            e.preventDefault();
                            post('/login');
                        }}
                    >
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
                            Log in
                        </Button>
                    </form>
                </Card>
            </div>
        </>
    );
}