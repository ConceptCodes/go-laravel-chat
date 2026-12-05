import { Form, Head } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';

export default function Login() {
    return (
        <main className="grid min-h-dvh place-items-center bg-muted/40 p-6">
            <Head title="Sign in" />
            <section
                aria-labelledby="login-title"
                className="w-full max-w-sm rounded-2xl border bg-card p-6 text-card-foreground sm:p-8"
            >
                <h1 id="login-title" className="font-serif text-4xl tracking-tight">
                    Sign in
                </h1>
                <p className="mt-2 text-sm text-muted-foreground">Use your invited account to access chat.</p>

                <Form action="/login" method="post" resetOnError={['password']} className="mt-8 grid gap-5">
                    {({ errors, processing }) => (
                        <>
                            <div className="grid gap-2">
                                <label htmlFor="email" className="text-sm font-medium">
                                    Email
                                </label>
                                <Input
                                    id="email"
                                    name="email"
                                    type="email"
                                    autoComplete="username"
                                    autoCapitalize="none"
                                    maxLength={254}
                                    required
                                    aria-invalid={Boolean(errors.email)}
                                    aria-describedby={errors.email ? 'email-error' : undefined}
                                    className="h-10"
                                />
                                {errors.email && (
                                    <p id="email-error" role="alert" className="text-sm text-destructive">
                                        {errors.email}
                                    </p>
                                )}
                            </div>
                            <div className="grid gap-2">
                                <label htmlFor="password" className="text-sm font-medium">
                                    Password
                                </label>
                                <Input
                                    id="password"
                                    name="password"
                                    type="password"
                                    autoComplete="current-password"
                                    required
                                    aria-invalid={Boolean(errors.password)}
                                    aria-describedby={errors.password ? 'password-error' : undefined}
                                    className="h-10"
                                />
                                {errors.password && (
                                    <p id="password-error" role="alert" className="text-sm text-destructive">
                                        {errors.password}
                                    </p>
                                )}
                            </div>
                            <Button type="submit" disabled={processing} className="h-10">
                                {processing ? 'Signing in…' : 'Sign in'}
                            </Button>
                        </>
                    )}
                </Form>
            </section>
        </main>
    );
}
