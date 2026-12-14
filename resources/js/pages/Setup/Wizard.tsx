import { Head, useForm } from '@inertiajs/react';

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
                <form
                    className="w-full max-w-sm space-y-4"
                    onSubmit={(e) => {
                        e.preventDefault();
                        post('/setup');
                    }}
                >
                    <h1 className="text-xl font-medium">Set up your business</h1>

                    <div>
                        <label className="block text-sm" htmlFor="tenant_name">
                            Business name
                        </label>
                        <input
                            id="tenant_name"
                            className="mt-1 w-full rounded-lg border dark:border-zinc-700 px-3 py-2 text-sm"
                            value={data.tenant_name}
                            onChange={(e) => setData('tenant_name', e.target.value)}
                        />
                        {errors.tenant_name && <p className="mt-1 text-sm text-red-500">{errors.tenant_name}</p>}
                    </div>

                    <div>
                        <label className="block text-sm" htmlFor="user_name">
                            Admin name
                        </label>
                        <input
                            id="user_name"
                            className="mt-1 w-full rounded-lg border dark:border-zinc-700 px-3 py-2 text-sm"
                            value={data.user_name}
                            onChange={(e) => setData('user_name', e.target.value)}
                        />
                        {errors.user_name && <p className="mt-1 text-sm text-red-500">{errors.user_name}</p>}
                    </div>

                    <div>
                        <label className="block text-sm" htmlFor="user_email">
                            Admin email
                        </label>
                        <input
                            id="user_email"
                            type="email"
                            className="mt-1 w-full rounded-lg border dark:border-zinc-700 px-3 py-2 text-sm"
                            value={data.user_email}
                            onChange={(e) => setData('user_email', e.target.value)}
                        />
                        {errors.user_email && <p className="mt-1 text-sm text-red-500">{errors.user_email}</p>}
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
                        Complete setup
                    </button>
                </form>
            </div>
        </>
    );
}
