import { Form, Head } from '@inertiajs/react';

import { Brand } from '@/components/chat/Brand';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';

import sky from '../../../images/sky.webp';

export default function Login() {
    return (
        <main className="signal-theme grid min-h-dvh bg-background md:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
            <Head title="Sign in | Signal" />
            <div className="relative isolate hidden min-h-dvh flex-col justify-end overflow-hidden bg-[#262e5b] p-12 text-white md:flex">
                <img src={sky} alt="" className="absolute inset-0 -z-10 size-full object-cover opacity-65" />
                <div className="absolute inset-0 -z-10 bg-linear-to-t from-[#20264b] to-transparent" />
                <p className="max-w-sm font-serif text-6xl leading-none tracking-tight">A little room to think.</p>
            </div>
            <div className="grid min-w-0 place-items-center p-6">
                <section aria-labelledby="login-title" className="w-full max-w-sm text-foreground">
                    <Brand />
                    <h1 id="login-title" className="mt-10 font-serif text-5xl tracking-tight">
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
            </div>
        </main>
    );
}
