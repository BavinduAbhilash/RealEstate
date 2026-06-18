import { FormEvent, useMemo, useState } from 'react';
import { ArrowRight, Compass, Lock, ShieldCheck } from 'lucide-react';
import { AdminDashboard } from '@reference/components/AdminDashboard';
import { mockListings, mockPayments, mockTourJobs } from '@reference/data/mockData';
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
  const [isAuthorized, setIsAuthorized] = useState(() => {
    if (!accessRequired) {
      return true;
    }
    return window.localStorage.getItem(ACCESS_STORAGE_KEY) === expectedCode;
  });
  const [accessError, setAccessError] = useState('');

  const handleAuthorize = (code: string) => {
    if (code === expectedCode) {
      window.localStorage.setItem(ACCESS_STORAGE_KEY, code);
      setAccessError('');
      setIsAuthorized(true);
      return;
    }
    setAccessError('Access code not accepted.');
  };

  const handleLogout = () => {
    window.localStorage.removeItem(ACCESS_STORAGE_KEY);
    setIsAuthorized(!accessRequired);
  };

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
    <div className="min-h-screen bg-neutral-950 text-white flex items-center justify-center px-4 font-sans">
      <form onSubmit={handleSubmit} className="w-full max-w-sm bg-white text-gray-900 rounded-2xl border border-neutral-800 p-6 space-y-5 shadow-2xl">
        <div className="space-y-2">
          <div className="w-10 h-10 bg-teal-600 rounded flex items-center justify-center">
            <Lock className="h-5 w-5 text-white" />
          </div>
          <div>
            <p className="text-[10px] uppercase font-mono font-bold tracking-wider text-rose-500">Separate Admin Access</p>
            <h1 className="text-xl font-display font-semibold text-gray-950">WalkEstate Control Panel</h1>
          </div>
          <p className="text-xs text-gray-500 leading-relaxed">
            Enter the local admin access code to open the management console on this separate port.
          </p>
        </div>

        <div className="space-y-2">
          <label htmlFor="admin-access-code" className="text-[10px] font-bold uppercase text-gray-500">
            Access code
          </label>
          <input
            id="admin-access-code"
            value={code}
            onChange={event => setCode(event.target.value)}
            className="w-full border border-gray-200 rounded-xl px-3 py-2 text-sm outline-none focus:ring-2 focus:ring-teal-500"
            autoComplete="current-password"
            type="password"
          />
          {error && <p className="text-[11px] font-semibold text-rose-600">{error}</p>}
        </div>

        <button className="w-full bg-neutral-900 hover:bg-neutral-800 text-white rounded-xl py-2.5 text-xs font-bold flex items-center justify-center gap-2">
          Open Admin Panel <ArrowRight className="h-4 w-4" />
        </button>
      </form>
    </div>
  );
}

function AdminWorkspace({ onLogout }: { onLogout: () => void }) {
  const [listings, setListings] = useState<PropertyListing[]>(mockListings);
  const [tourJobs, setTourJobs] = useState<TourJob[]>(mockTourJobs);
  const [payments, setPayments] = useState<PlatformPayment[]>(mockPayments);
  const publicWebUrl = import.meta.env.VITE_PUBLIC_WEB_URL || 'http://127.0.0.1:3000';

  const approvedLabel = useMemo(() => `${listings.filter(listing => listing.status === 'Live').length} live`, [listings]);

  const handleUpdateListingStatus = (id: string, status: ListingStatus) => {
    setListings(prev => prev.map(listing => (listing.id === id ? { ...listing, status } : listing)));
  };

  const handleUpdateTourJob = (id: string, status: TourJobStatus, progress: number, error?: string) => {
    setTourJobs(prev => prev.map(job => {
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
    setPayments(prev => prev.map(p => (p.id === id ? { ...p, status: 'Refunded' as PaymentStatus } : p)));
  };

  return (
    <div className="min-h-screen bg-slate-50 flex flex-col font-sans text-gray-800 antialiased selection:bg-teal-500 selection:text-white">
      <div className="bg-neutral-900 border-b border-neutral-800 text-xs px-4 py-2.5 flex flex-wrap items-center justify-between gap-4 text-white font-sans">
        <div className="flex items-center gap-2">
          <span className="h-2 w-2 rounded-full bg-emerald-505 animate-pulse"></span>
          <p className="font-semibold text-gray-300">
            <strong>Admin Panel:</strong> separate port and access boundary
          </p>
        </div>
        <div className="flex items-center gap-3 text-[11px] font-bold">
          <span className="hidden sm:inline-flex items-center gap-1 text-neutral-400">
            <ShieldCheck className="h-3 w-3 text-teal-500" /> {approvedLabel}
          </span>
          <a href={publicWebUrl} className="text-gray-400 hover:text-white">
            Public site
          </a>
          <button onClick={onLogout} className="bg-neutral-800 hover:bg-neutral-700 border border-neutral-700 px-3 py-1 rounded">
            Lock
          </button>
        </div>
      </div>

      <header className="sticky top-0 z-45 bg-white border-b border-slate-200 transition-all h-16 px-6 flex items-center justify-between">
        <div className="flex items-center gap-2">
          <div className="w-8 h-8 bg-teal-600 rounded flex items-center justify-center">
            <span className="text-white font-bold text-xl leading-none">W</span>
          </div>
          <div>
            <h1 className="text-lg font-extrabold tracking-tight text-slate-900">
              WalkEstate <span className="text-teal-600">Admin</span>
            </h1>
            <p className="text-[10px] text-gray-400 font-bold uppercase hidden sm:block">Control Panel</p>
          </div>
        </div>
        <span className="hidden sm:inline-flex items-center gap-1 text-[11px] text-slate-500 font-medium">
          <Compass className="h-4 w-4 text-teal-600" /> Management Console
        </span>
      </header>

      <main className="flex-1 max-w-6xl mx-auto px-4 sm:px-6 py-8 w-full">
        <AdminDashboard
          listings={listings}
          tourJobs={tourJobs}
          payments={payments}
          onReviewListing={handleUpdateListingStatus}
          onRetryTourJob={(id) => handleUpdateTourJob(id, 'Creating 3D Model', 55)}
          onCancelTourJob={(id) => handleUpdateTourJob(id, 'Failed', 10, 'Compilation cancelled manually by server admin.')}
          onRefundPayment={handleRefundPayment}
          onCreditOwner={(ownerId, amount) => {
            console.log(`Credited account owner ${ownerId} with ${amount}`);
          }}
        />
      </main>
    </div>
  );
}

