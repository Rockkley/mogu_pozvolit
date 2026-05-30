import type React from 'react';
interface TopBarProps {
    title: string;
    onBack?: () => void;
    actions?: React.ReactNode;
}

export function TopBar({ title, onBack, actions }: TopBarProps) {
    return (
        <header className="screen-top">
            {onBack ? <button className="dot dot-back" type="button" aria-label="Назад" onClick={onBack} /> : <span />}
            <h1>{title}</h1>
            <div className="top-actions">{actions}</div>
        </header>
    );
}
