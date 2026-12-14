import { Head, useForm } from '@inertiajs/react';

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
                <form
                    className="w-full max-w-sm space-y-4"
                    onSubmit={(e) => {
                        e.preventDefault();
                        post('/login');
                    }}
                >
                    <h1 className="text-xl font-medium">Log in</h1>

                    <div>
                        <label className="block text-sm" htmlFor="email">
                            Email
                        </label>
                        <input
                            id="email"
                            type="email"
                            className="mt-1 w-full rounded-lg border dark:border-zinc-700 px-3 py-2 text-sm"
                            value={data.email}
                            onChange={(e) => setData('email', e.target.value)}
                        />
                        {errors.email && <p className="mt-1 text-sm text-red-500">{errors.email}</p>}
                    </div>

                    <div>
                        <label className="block text-sm" htmlFor="password">
                            Password
                        </label>
                        <input
                            id="password"
                            type="password"
                            className="mt-1 w-full rounded-lg border dark:border-zinc-700 px-3 py-2 text-sm"
                            value={data.password}
                            onChange={(e) => setData('password', e.target.value)}
                        />
                        {errors.password && <p className="mt-1 text-sm text-red-500">{errors.password}</p>}
                    </div>

                    <button
                        type="submit"
                        disabled={processing}
                        className="w-full rounded-lg bg-zinc-900 px-3 py-2 text-sm text-white"
                    >
                        Log in
                    </button>
                </form>
            </div>
        </>
    );
}
