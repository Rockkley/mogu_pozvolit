interface ConfirmModalProps {
    message: string;
    confirmLabel?: string;
    onConfirm: () => void;
    onCancel: () => void;
}

/**
 * Accessible confirmation dialog.
 * role="alertdialog" signals urgency to assistive technologies.
 * Clicking the backdrop dismisses (cancels) the dialog.
 */
export function ConfirmModal({
                                 message,
                                 confirmLabel = 'Удалить',
                                 onConfirm,
                                 onCancel,
                             }: ConfirmModalProps) {
    return (
        <div
            className="modal-backdrop"
            role="presentation"
            onMouseDown={(event) => {
                if (event.target === event.currentTarget) onCancel();
            }}
        >
            <section
                className="modal confirm-modal"
                role="alertdialog"
                aria-modal="true"
                aria-label="Подтверждение действия"
            >
                <p className="confirm-message">{message}</p>
                <div className="confirm-actions">
                    <button className="btn-main secondary" type="button" onClick={onCancel}>
                        Отмена
                    </button>
                    <button className="btn-main danger" type="button" onClick={onConfirm}>
                        {confirmLabel}
                    </button>
                </div>
            </section>
        </div>
    );
}