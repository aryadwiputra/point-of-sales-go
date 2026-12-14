import { Head, useForm } from '@inertiajs/react';

export default function ConfirmPassword() {
    const { data, setData, post, processing, errors } = useForm({ password: '' });

    return (
        <>
            <Head title="Konfirmasi Password" />
            <div className="flex min-h-screen items-center justify-center p-6">
                <form
                    className="w-full max-w-sm space-y-4 rounded-lg border dark:border-zinc-700 p-6"
                    onSubmit={(event) => {
                        event.preventDefault();
                        post('/confirm-password');
                    }}
                >
                    <h1 className="text-lg font-medium">Konfirmasi Password</h1>
                    <p className="text-sm text-zinc-500 dark:text-zinc-400 dark:text-zinc-500">
                        Aksi sensitif memerlukan konfirmasi password ulang.
                    </p>

                    <input
                        type="password"
                        placeholder="password"
                        className="w-full rounded border dark:border-zinc-700 p-2 text-sm"
                        value={data.password}
                        onChange={(event) => setData('password', event.target.value)}
                    />
                    {errors.password && <p className="text-sm text-red-500">{errors.password}</p>}

                    <button
                        type="submit"
                        disabled={processing || !data.password}
                        className="w-full rounded-lg bg-zinc-900 px-3 py-2 text-sm text-white disabled:opacity-50"
                    >
                        Konfirmasi
                    </button>
                </form>
            </div>
        </>
    );
}
