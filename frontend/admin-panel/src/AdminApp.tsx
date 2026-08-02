import { FormEvent, useEffect, useMemo, useState } from 'react';
import { ArrowRight, ExternalLink, Lock, ShieldCheck } from 'lucide-react';
import { AdminDashboard } from '@reference/components/AdminDashboard';
import { mockListings, mockPayments, mockTourJobs } from '@reference/data/mockData';
import { WalkEstateLoader, WalkEstateLogo, WalkEstateMark } from '../../shared/WalkEstateBrand';
import type {
  ListingStatus,
  PaymentStatus,
  PlatformPayment,
  PropertyListing,
  TourJob,
  TourJobStatus
} from '@reference/types';

const ACCESS_STORAGE_KEY = 'walkestate-admin-access';

export default function AdminApp() {
  const accessRequired = import.meta.env.VITE_ADMIN_ACCESS_REQUIRED !== 'false';
  const expectedCode = import.meta.env.VITE_ADMIN_ACCESS_CODE || 'walkestate-admin-local';
  const [isLoading, setIsLoading] = useState(true);
  const [isAuthorized, setIsAuthorized] = useState(() => {
    if (!accessRequired) {
      return true;
    }
    return window.localStorage.getItem(ACCESS_STORAGE_KEY) === expectedCode;
  });
  const [accessError, setAccessError] = useState('');

  useEffect(() => {
    const timer = window.setTimeout(() => setIsLoading(false), 850);
    return () => window.clearTimeout(timer);
  }, []);

  const handleAuthorize = (code: string) => {
    if (code === expectedCode) {
      window.localStorage.setItem(ACCESS_STORAGE_KEY, code);
      setAccessError('');
      setIsAuthorized(true);
      return;
    }
    setAccessError('That access code was not accepted. Check the local environment value and try again.');
  };

  const handleLogout = () => {
    window.localStorage.removeItem(ACCESS_STORAGE_KEY);
    setIsAuthorized(!accessRequired);
  };

  if (isLoading) {
    return <WalkEstateLoader message="Securing the management workspace…" />;
  }

  if (!isAuthorized) {
    return <AdminAccessScreen error={accessError} onAuthorize={handleAuthorize} />;
  }

  return <AdminWorkspace onLogout={handleLogout} />;
}

function AdminAccessScreen({ error, onAuthorize }: { error: string; onAuthorize: (code: string) => void }) {
  const [code, setCode] = useState('');

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    onAuthorize(code.trim());
  };

  return (
    <div className="walkestate-shell walk-admin-shell we-admin-access">
      <div className="we-admin-access-mesh" aria-hidden="true" />
      <section className="we-admin-access-intro">
        <WalkEstateLogo inverse />
        <span className="we-admin-access-kicker">Private management surface</span>
        <h1>Keep every listing, tour, and payment moving.</h1>
        <p>A focused operational workspace for the WalkEstate verification and marketplace team.</p>
        <div className="we-admin-access-points">
          <span><ShieldCheck size={16} /> Review identity and document signals</span>
          <span><ShieldCheck size={16} /> Monitor AI tour reconstruction</span>
          <span><ShieldCheck size={16} /> Resolve listing and payment exceptions</span>
        </div>
      </section>

      <form onSubmit={handleSubmit} className="we-admin-access-card">
        <WalkEstateMark className="we-admin-access-mark" />
        <div>
          <span>Authorized team only</span>
          <h2>Open control center</h2>
          <p>Enter the local admin access code to continue.</p>
        </div>
        <label htmlFor="admin-access-code">Access code</label>
        <div className="we-admin-password-field">
          <Lock size={16} />
          <input
            id="admin-access-code"
            value={code}
            onChange={event => setCode(event.target.value)}
            autoComplete="current-password"
            type="password"
            placeholder="Enter secure code"
            autoFocus
          />
        </div>
        {error && <p className="we-admin-access-error" role="alert">{error}</p>}
        <button className="we-primary-button" type="submit">Enter workspace <ArrowRight size={15} /></button>
        <small>Local development access boundary · Production should use gateway identity controls.</small>
      </form>
    </div>
  );
}

function AdminWorkspace({ onLogout }: { onLogout: () => void }) {
  const [listings, setListings] = useState<PropertyListing[]>(mockListings);
  const [tourJobs, setTourJobs] = useState<TourJob[]>(mockTourJobs);
  const [payments, setPayments] = useState<PlatformPayment[]>(mockPayments);
  const publicWebUrl = import.meta.env.VITE_PUBLIC_WEB_URL || 'http://127.0.0.1:3000';

  const approvedLabel = useMemo(() => `${listings.filter(listing => listing.status === 'Live').length} listings live`, [listings]);

  const handleUpdateListingStatus = (id: string, status: ListingStatus) => {
    setListings(previous => previous.map(listing => (listing.id === id ? { ...listing, status } : listing)));
  };

  const handleUpdateTourJob = (id: string, status: TourJobStatus, progress: number, error?: string) => {
    setTourJobs(previous => previous.map(job => {
      if (job.id !== id) {
        return job;
      }
      const updated = { ...job, status, progressPercentage: progress };
      if (error) {
        updated.errorMessage = error;
      }
      return updated;
    }));
  };

  const handleRefundPayment = (id: string) => {
    setPayments(previous => previous.map(payment => (
      payment.id === id ? { ...payment, status: 'Refunded' as PaymentStatus } : payment
    )));
  };

  return (
    <div className="walkestate-shell walk-admin-shell flex min-h-screen flex-col antialiased">
      <header className="we-header">
        <div className="we-header-inner">
          <WalkEstateLogo label="WalkEstate management console" />
          <div className="we-header-actions">
            <span className="we-trust-chip"><ShieldCheck /> {approvedLabel}</span>
            <a className="we-secondary-button" href={publicWebUrl}>Public site <ExternalLink size={13} /></a>
            <button className="we-primary-button" onClick={onLogout}><Lock size={13} /> Lock</button>
          </div>
        </div>
      </header>

      <div className="we-admin-banner">
        <div><strong>Marketplace control center</strong><span>Review risk, quality, payments, and live supply from one calm workspace.</span></div>
        <span className="we-new-badge">SECURE SESSION</span>
      </div>

      <main className="we-page-wrap flex-1 pt-6">
        <AdminDashboard
          listings={listings}
          tourJobs={tourJobs}
          payments={payments}
          onReviewListing={handleUpdateListingStatus}
          onRetryTourJob={id => handleUpdateTourJob(id, 'Creating 3D Model', 55)}
          onCancelTourJob={id => handleUpdateTourJob(id, 'Failed', 10, 'Compilation cancelled manually by server admin.')}
          onRefundPayment={handleRefundPayment}
          onCreditOwner={(ownerId, amount) => console.log(`Credited account owner ${ownerId} with ${amount}`)}
        />
      </main>
    </div>
  );
}
