import type { CSSProperties } from 'react';

type LogoProps = {
  compact?: boolean;
  inverse?: boolean;
  className?: string;
  label?: string;
};

export function WalkEstateMark({ className = '', inverse = false }: Pick<LogoProps, 'className' | 'inverse'>) {
  const stroke = inverse ? '#ffffff' : '#ffffff';

  return (
    <span className={`we-mark ${inverse ? 'we-mark-inverse' : ''} ${className}`} aria-hidden="true">
      <svg viewBox="0 0 64 64" fill="none" role="presentation">
        <defs>
          <linearGradient id="walkestate-mark-gradient" x1="8" y1="5" x2="57" y2="58" gradientUnits="userSpaceOnUse">
            <stop stopColor="#159BFF" />
            <stop offset="0.55" stopColor="#0866FF" />
            <stop offset="1" stopColor="#064AC5" />
          </linearGradient>
        </defs>
        <rect x="2" y="2" width="60" height="60" rx="19" fill="url(#walkestate-mark-gradient)" />
        <path className="we-mark-roof" d="M12 25.5 23.5 15 32 22.2 40.5 15 52 25.5" stroke={stroke} strokeWidth="4.2" strokeLinecap="round" strokeLinejoin="round" pathLength="1" />
        <path className="we-mark-route" d="M14.5 29 22.6 49 32 31 41.4 49 49.5 29" stroke={stroke} strokeWidth="4.7" strokeLinecap="round" strokeLinejoin="round" pathLength="1" />
        <circle className="we-mark-point" cx="32" cy="31" r="3.1" fill="#BCE3FF" stroke="#fff" strokeWidth="1.5" />
      </svg>
    </span>
  );
}

export function WalkEstateLogo({ compact = false, inverse = false, className = '', label = 'WalkEstate home' }: LogoProps) {
  return (
    <span className={`we-logo ${inverse ? 'we-logo-inverse' : ''} ${className}`} role="img" aria-label={label}>
      <WalkEstateMark inverse={inverse} />
      {!compact && (
        <span className="we-wordmark" aria-hidden="true">
          <span>Walk</span><span>Estate</span>
        </span>
      )}
    </span>
  );
}

export function WalkEstateLoader({ message = 'Opening your property world…' }: { message?: string }) {
  return (
    <div className="we-loader" role="status" aria-live="polite" aria-busy="true">
      <div className="we-loader-inner">
        <div className="we-loader-stage">
          <span className="we-loader-orbit" aria-hidden="true"><i /></span>
          <WalkEstateMark className="we-loader-mark" />
        </div>
        <div className="we-loader-wordmark" aria-label="WalkEstate"><span>Walk</span><span>Estate</span></div>
        <p>{message}</p>
        <span className="we-loader-track" aria-hidden="true"><i /></span>
      </div>
    </div>
  );
}

export function WalkEstateHeroVisual({ className = '' }: { className?: string }) {
  const routeStyle = { '--route-delay': '0ms' } as CSSProperties;
  const routeStyleTwo = { '--route-delay': '700ms' } as CSSProperties;

  return (
    <div className={`we-hero-visual ${className}`} role="img" aria-label="WalkEstate animated property discovery network">
      <span className="we-hero-halo" aria-hidden="true" />
      <span className="we-hero-orbit we-hero-orbit-outer" aria-hidden="true"><i /></span>
      <span className="we-hero-orbit we-hero-orbit-inner" aria-hidden="true"><i /></span>

      <div className="we-hero-mark-panel">
        <WalkEstateMark className="we-hero-mark" />
        <div className="we-hero-mini-wordmark" aria-hidden="true">WalkEstate</div>
        <span className="we-hero-route-line" style={routeStyle} aria-hidden="true" />
        <span className="we-hero-route-line we-hero-route-line-two" style={routeStyleTwo} aria-hidden="true" />
      </div>

      <div className="we-hero-float-card we-hero-float-card-one" aria-hidden="true">
        <span className="we-float-icon">3D</span>
        <span><strong>Walk inside</strong><small>before you visit</small></span>
      </div>
      <div className="we-hero-float-card we-hero-float-card-two" aria-hidden="true">
        <span className="we-float-dot" />
        <span><strong>Owner verified</strong><small>direct contact</small></span>
      </div>
      <span className="we-hero-pin we-hero-pin-one" aria-hidden="true" />
      <span className="we-hero-pin we-hero-pin-two" aria-hidden="true" />
    </div>
  );
}
