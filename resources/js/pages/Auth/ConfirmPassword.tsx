import { Head, useForm } from '@inertiajs/react';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import Field from '@/components/ui/Field';
import Input from '@/components/ui/Input';

export default function ConfirmPassword() {
    const { data, setData, post, processing, errors } = useForm({ password: '' });

    return (
        <>
            <Head title="Konfirmasi Password" />
            <div className="flex min-h-screen items-center justify-center p-6">
                <Card
                    title="Konfirmasi Password"
                    description="Aksi sensitif memerlukan konfirmasi password ulang."
                    className="w-full max-w-sm"
                >
                    <form
                        className="space-y-4"
                        onSubmit={(event) => {
                            event.preventDefault();
                            post('/confirm-password');
                        }}
                    >
                        <Field label="Password" error={errors.password}>
                            <Input
                                type="password"
                                placeholder="password"
                                value={data.password}
                                onChange={(event) => setData('password', event.target.value)}
                            />
                        </Field>

                        <Button type="submit" disabled={!data.password} loading={processing} fullWidth>
                            Konfirmasi
                        </Button>
                    </form>
                </Card>
            </div>
        </>
    );
}