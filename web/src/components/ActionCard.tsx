interface ActionCardProps {
    icon: string;
    iconClass: string;
    title: string;
    subtitle: string;
    onClick: () => void;
}

export function ActionCard({ icon, iconClass, title, subtitle, onClick }: ActionCardProps) {
    return (
        <button className="action-card" type="button" onClick={onClick}>
            <div className={`action-card__icon ${iconClass}`}>
                <img src={icon} alt="" className="action-card__icon-img" />
            </div>
            <div className="action-card__content">
                <div className="action-card__title">{title}</div>
                <div className="action-card__subtitle">{subtitle}</div>
            </div>
            <div className="action-card__arrow">›</div>
        </button>
    );
}