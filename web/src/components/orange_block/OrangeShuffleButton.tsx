import { useState } from 'react';

interface Props {
    canShuffle: boolean;
    onShuffle: () => void;
}

export function OrangeShuffleButton({
                                        canShuffle,
                                        onShuffle,
                                    }: Props) {
    const [rotation, setRotation] = useState(0);
    const [pressed, setPressed] = useState(false);

    return (
        <div className="ob-or-wrap">
            <button
                className="ob-or-btn"
                disabled={!canShuffle}
                onClick={onShuffle}
                onPointerDown={() => setPressed(true)}
                onPointerUp={() => {
                    if (!pressed) return;
                    setPressed(false);
                    setRotation(r => r + 360);
                }}
                onPointerLeave={() => setPressed(false)}
                style={{
                    '--arrow-rotate': `${rotation}deg`,
                    '--arrow-scale': pressed ? 0.8 : 1,
                } as React.CSSProperties}
            >
                <span className="ob-or-icon">↻</span>
                <span className="ob-or-label">или</span>
            </button>
        </div>
    );
}