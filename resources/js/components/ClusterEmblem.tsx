export function ClusterEmblem({ className }: { className?: string }) {
    return (
        <svg
            viewBox="0 0 36 36"
            fill="none"
            xmlns="http://www.w3.org/2000/svg"
            aria-hidden="true"
            className={className}
        >
            <circle cx="18" cy="18" r="15" stroke="currentColor" strokeWidth="1.5" strokeOpacity="0.65" />
            <ellipse cx="18" cy="18" rx="14" ry="6" transform="rotate(-28 18 18)" stroke="#4fd1c5" strokeWidth="1.35" />
            <circle cx="18" cy="18" r="3.75" fill="currentColor" />
            <circle cx="28" cy="12" r="2" fill="#e06c53" />
        </svg>
    );
}
