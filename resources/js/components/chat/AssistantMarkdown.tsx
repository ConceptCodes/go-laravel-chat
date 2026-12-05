import Markdown, { type Components } from 'react-markdown';
import remarkGfm from 'remark-gfm';

export function safeWebURL(value: string) {
    try {
        const url = new URL(value);
        if ((url.protocol === 'https:' || url.protocol === 'http:') && !url.username && !url.password) {
            return url.href;
        }
    } catch {
        return undefined;
    }
}

const components: Components = {
    a: ({ href, children, id, ...props }) => {
        if (!href) return <span>{children}</span>;
        const external = !href.startsWith('#');
        return (
            <a
                id={id}
                href={href}
                target={external ? '_blank' : undefined}
                rel={external ? 'noreferrer' : undefined}
                aria-describedby={props['aria-describedby']}
            >
                {children}
            </a>
        );
    },
    table: ({ children }) => (
        <div className="overflow-x-auto">
            <table>{children}</table>
        </div>
    ),
};

export function AssistantMarkdown({ text }: { text: string }) {
    return (
        <div className="assistant-markdown min-w-0 text-sm leading-7 wrap-break-word">
            <Markdown
                remarkPlugins={[remarkGfm]}
                components={components}
                skipHtml
                disallowedElements={['img']}
                urlTransform={(url) => (url.startsWith('#') ? url : (safeWebURL(url) ?? ''))}
            >
                {text}
            </Markdown>
        </div>
    );
}
