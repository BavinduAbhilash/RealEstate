import { useState } from 'react';
import {
  Compass,
  Lock,
  Menu,
  PlusCircle,
  ShieldCheck,
  Sparkles,
  User,
  X
} from 'lucide-react';
import { mockLeads, mockListings, mockPayments, mockTourJobs } from '@reference/data/mockData';
import { LanguageSwitcher } from '@reference/components/SharedComponents';
import { LandingPage } from '@reference/components/LandingPage';
import { SearchPage } from '@reference/components/SearchPage';
import { DetailsPage } from '@reference/components/DetailsPage';
import { TourViewerPage } from '@reference/components/TourViewerPage';
import { OwnerDashboard } from '@reference/components/OwnerDashboard';
import { PricingPage } from '@reference/components/PricingPage';
import type {
  AppLanguage,
  Lead,
  LeadStatus,
  ListingStatus,
  PaymentStatus,
  PlatformPayment,
  PropertyListing,
  TourJob,
  TourJobStatus
} from '@reference/types';

type PublicRoute = 'home' | 'search' | 'details' | 'tour' | 'pricing' | 'owner_dashboard';

export default function PublicApp() {
  const [listings, setListings] = useState<PropertyListing[]>(mockListings);
  const [tourJobs, setTourJobs] = useState<TourJob[]>(mockTourJobs);
  const [leads, setLeads] = useState<Lead[]>(mockLeads);
  const [payments, setPayments] = useState<PlatformPayment[]>(mockPayments);
  const [currentLang, setCurrentLang] = useState<AppLanguage>('en');
  const [activeRoute, setActiveRoute] = useState<PublicRoute>('home');
  const [selectedPropertyId, setSelectedPropertyId] = useState<string>('prop-1');
  const [selectedTourId, setSelectedTourId] = useState<string>('');
  const [activePersona, setActivePersona] = useState<'buyer' | 'owner'>('buyer');
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);

  const handleAddListing = (newListing: PropertyListing) => {
    setListings(prev => [newListing, ...prev]);
  };

  const handleUpdateListingStatus = (id: string, status: ListingStatus) => {
    setListings(prev => prev.map(l => (l.id === id ? { ...l, status } : l)));
  };

  const handleAddTourJob = (newJob: TourJob) => {
    setTourJobs(prev => [newJob, ...prev]);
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

      if (status === 'Published') {
        setListings(lstImg => lstImg.map(lst => {
          if (lst.id === job.propertyId) {
            return {
              ...lst,
              walkTourEnabled: true,
              walkTourUrl: `${job.propertyId}-tour`
            };
          }
          return lst;
        }));
      }

      return updated;
    }));
  };

  const handleAddLead = (leadData: Partial<Lead>) => {
    const newLead: Lead = {
      id: `lead-${Date.now()}`,
      buyerName: leadData.buyerName || 'Anonymous',
      buyerPhone: leadData.buyerPhone || '077 000 0000',
      buyerEmail: leadData.buyerEmail || 'visitor@gmail.com',
      message: leadData.message || 'Intersted in property.',
      propertyId: leadData.propertyId || 'prop-1',
      propertyTitle: leadData.propertyTitle || 'Listing',
      status: 'New',
      whatsappClicked: false,
      callClicked: false,
      date: new Date().toISOString().substring(0, 16).replace('T', ' '),
      notes: ''
    };
    setLeads(prev => [newLead, ...prev]);
  };

  const handleUpdateLeadStatus = (leadId: string, status: LeadStatus) => {
    setLeads(prev => prev.map(l => (l.id === leadId ? { ...l, status } : l)));
  };

  const handleSaveLeadNotes = (leadId: string, notes: string) => {
    setLeads(prev => prev.map(l => (l.id === leadId ? { ...l, notes } : l)));
  };

  const handleAddPayment = (newPayment: PlatformPayment) => {
    setPayments(prev => [newPayment, ...prev]);
  };

  const selectedProperty = listings.find(l => l.id === selectedPropertyId) || listings[0];
  const adminPanelUrl = import.meta.env.VITE_ADMIN_PANEL_URL || 'http://127.0.0.1:3002';

  return (
    <div className="min-h-screen bg-slate-50 flex flex-col font-sans text-gray-800 antialiased selection:bg-teal-500 selection:text-white overflow-x-hidden">
      <div className="bg-neutral-900 border-b border-neutral-800 text-xs px-4 py-2.5 flex flex-col sm:flex-row sm:flex-wrap items-stretch sm:items-center justify-between gap-3 sm:gap-4 text-white font-sans">
        <div className="flex items-center gap-2">
          <span className="h-2 w-2 rounded-full bg-emerald-505 animate-pulse"></span>
          <p className="font-semibold text-gray-300">
            <strong>Prototype Guide:</strong> Switch role views immediately to check custom features
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-3 min-w-0">
          <div className="flex max-w-full overflow-x-auto bg-neutral-800 p-0.5 rounded-lg border border-neutral-700">
            <button
              onClick={() => {
                setActivePersona('buyer');
                setActiveRoute('home');
              }}
              className={`px-3 py-1 rounded text-[11px] font-bold flex shrink-0 items-center gap-1 transition-colors capitalize ${
                activePersona === 'buyer' ? 'bg-teal-600 text-white shadow-xs' : 'text-gray-400 hover:text-white'
              }`}
            >
              <User className="h-3 w-3" /> Property Buyer View
            </button>
            <button
              onClick={() => {
                setActivePersona('owner');
                setActiveRoute('owner_dashboard');
              }}
              className={`px-3 py-1 rounded text-[11px] font-bold flex shrink-0 items-center gap-1 transition-colors capitalize ${
                activePersona === 'owner' ? 'bg-teal-600 text-white shadow-xs' : 'text-gray-400 hover:text-white'
              }`}
            >
              <PlusCircle className="h-3 w-3" /> Owner Dashboard
            </button>
            <button
              onClick={() => {
                window.location.href = adminPanelUrl;
              }}
              className="px-3 py-1 rounded text-[11px] font-bold flex shrink-0 items-center gap-1 transition-colors capitalize text-gray-400 hover:text-white"
            >
              <Lock className="h-3 w-3" /> Admin Panel
            </button>
          </div>

          <LanguageSwitcher currentLang={currentLang} onChangeLang={setCurrentLang} />
        </div>
      </div>

      {activeRoute !== 'tour' && (
        <header className="sticky top-0 z-45 bg-white border-b border-slate-200 transition-all min-h-16 px-4 sm:px-6 py-3 flex items-center justify-between gap-3">
          <div className="flex items-center gap-4 sm:gap-6 min-w-0">
            <div
              onClick={() => {
                setActiveRoute('home');
                setActivePersona('buyer');
              }}
              className="flex items-center gap-2 cursor-pointer group"
            >
              <div className="w-8 h-8 bg-teal-600 rounded flex items-center justify-center group-hover:scale-105 transition-transform duration-300">
                <span className="text-white font-bold text-xl leading-none">W</span>
              </div>
              <h1 className="text-lg font-extrabold tracking-tight text-slate-900 whitespace-nowrap">
                WalkEstate <span className="text-teal-600">SL</span>
              </h1>
            </div>

            <nav className="hidden lg:flex items-center gap-5 text-xs font-semibold text-slate-600">
              <button
                onClick={() => {
                  setActiveRoute('home');
                  setActivePersona('buyer');
                }}
                className={`hover:text-teal-600 cursor-pointer transition-colors ${activeRoute === 'home' ? 'text-teal-600' : ''}`}
              >
                Buy
              </button>

              <button
                onClick={() => {
                  setActiveRoute('search');
                  setActivePersona('buyer');
                }}
                className={`hover:text-teal-600 cursor-pointer transition-colors ${activeRoute === 'search' ? 'text-teal-600' : ''}`}
              >
                Rent & Land
              </button>

              <button
                onClick={() => {
                  setActiveRoute('pricing');
                  setActivePersona('buyer');
                }}
                className={`hover:text-teal-600 cursor-pointer transition-colors ${activeRoute === 'pricing' ? 'text-teal-605 flex items-center gap-1 font-bold' : ''}`}
              >
                AI Tours <span className="bg-teal-100 text-teal-700 text-[9px] px-1.5 py-0.5 rounded font-bold">NEW</span>
              </button>

              <button
                onClick={() => {
                  setActiveRoute('owner_dashboard');
                  setActivePersona('owner');
                }}
                className={`hover:text-teal-600 cursor-pointer transition-colors ${activeRoute === 'owner_dashboard' ? 'text-teal-600' : ''}`}
              >
                Owner Dashboard
              </button>

              <button
                onClick={() => {
                  window.location.href = adminPanelUrl;
                }}
                className="hover:text-teal-600 cursor-pointer transition-colors text-slate-400 flex items-center gap-1"
              >
                <Lock className="h-3 w-3" /> Management
              </button>
            </nav>
          </div>

          <div className="flex items-center gap-2 sm:gap-4 shrink-0">
            <span className="hidden xl:inline-flex items-center gap-1 text-[11px] text-slate-500 font-medium">
              <ShieldCheck className="h-4 w-4 text-teal-600" /> Broker-Free Verified
            </span>

            <button
              onClick={() => {
                setActivePersona('owner');
                setActiveRoute('owner_dashboard');
              }}
              className="mobile-list-property px-3 sm:px-4 py-2 bg-slate-900 hover:bg-slate-800 text-white rounded font-bold text-xs shadow-lg shadow-slate-200 transition-all cursor-pointer"
            >
              List Property
            </button>

            <button
              onClick={() => setMobileMenuOpen(prev => !prev)}
              className="lg:hidden border border-slate-200 p-1 rounded hover:bg-slate-50 text-slate-600"
            >
              {mobileMenuOpen ? <X className="h-5 w-5" /> : <Menu className="h-5 w-5" />}
            </button>
          </div>
        </header>
      )}

      {mobileMenuOpen && activeRoute !== 'tour' && (
        <div className="md:hidden bg-white border-b border-gray-200 px-6 py-4 flex flex-col gap-3 font-semibold text-xs text-gray-700 z-40 relative">
          <button onClick={() => { setActiveRoute('home'); setMobileMenuOpen(false); }} className="text-left py-1 hover:text-teal-600">Home</button>
          <button onClick={() => { setActiveRoute('search'); setMobileMenuOpen(false); }} className="text-left py-1 hover:text-teal-600">Buy Properties</button>
          <button onClick={() => { setActiveRoute('pricing'); setMobileMenuOpen(false); }} className="text-left py-1 hover:text-teal-600">AI Tours & Pricing</button>
          <button onClick={() => { setActiveRoute('owner_dashboard'); setActivePersona('owner'); setMobileMenuOpen(false); }} className="text-left py-1 hover:text-teal-600">My Owner Workspace</button>
          <a href={adminPanelUrl} className="text-left py-1 text-gray-400">Admin Login</a>
        </div>
      )}

      <main className={`flex-1 ${activeRoute === 'tour' ? '' : 'max-w-6xl mx-auto px-4 sm:px-6 py-8 w-full'}`}>
        {activeRoute === 'home' && (
          <LandingPage
            currentLang={currentLang}
            featuredListings={listings}
            onNavigateToSearch={() => setActiveRoute('search')}
            onNavigateToDetails={(id) => {
              setSelectedPropertyId(id);
              setActiveRoute('details');
            }}
            onNavigateToListProperty={() => {
              setActivePersona('owner');
              setActiveRoute('owner_dashboard');
            }}
            onNavigateToPricing={() => setActiveRoute('pricing')}
            onNavigateToTour={(tourId) => {
              setSelectedTourId(tourId);
              setActiveRoute('tour');
            }}
          />
        )}

        {activeRoute === 'search' && (
          <SearchPage
            currentLang={currentLang}
            listings={listings}
            onNavigateToDetails={(id) => {
              setSelectedPropertyId(id);
              setActiveRoute('details');
            }}
            onNavigateToTour={(tourId) => {
              setSelectedTourId(tourId);
              setActiveRoute('tour');
            }}
          />
        )}

        {activeRoute === 'details' && (
          <DetailsPage
            currentLang={currentLang}
            property={selectedProperty}
            allProperties={listings}
            onNavigateBack={() => setActiveRoute('search')}
            onNavigateToTour={(tourId) => {
              setSelectedTourId(tourId);
              setActiveRoute('tour');
            }}
            onNavigateToDetails={(id) => {
              setSelectedPropertyId(id);
              setActiveRoute('details');
            }}
            onSubmitContactForm={handleAddLead}
          />
        )}

        {activeRoute === 'tour' && (
          <TourViewerPage
            currentLang={currentLang}
            property={selectedProperty}
            onExitTour={() => {
              setActiveRoute('details');
            }}
          />
        )}

        {activeRoute === 'pricing' && (
          <PricingPage
            currentLang={currentLang}
            onNavigateToCreateListing={() => {
              setActivePersona('owner');
              setActiveRoute('owner_dashboard');
            }}
          />
        )}

        {activeRoute === 'owner_dashboard' && (
          <OwnerDashboard
            ownerId="owner-101"
            listings={listings}
            tourJobs={tourJobs}
            leads={leads}
            payments={payments}
            onAddListing={handleAddListing}
            onUpdateListingStatus={handleUpdateListingStatus}
            onAddTourJob={handleAddTourJob}
            onUpdateTourJob={handleUpdateTourJob}
            onUpdateLeadStatus={handleUpdateLeadStatus}
            onSaveLeadNotes={handleSaveLeadNotes}
            onAddPayment={handleAddPayment}
            currentLang={currentLang}
          />
        )}
      </main>

      {activeRoute !== 'tour' && (
        <footer className="bg-white border-t border-gray-150 py-12 px-6 text-xs text-gray-500 mt-auto">
          <div className="max-w-6xl mx-auto grid grid-cols-1 md:grid-cols-4 gap-8">
            <div className="space-y-3">
              <div className="flex items-center gap-1 font-display font-bold text-gray-950 text-sm">
                <Compass className="h-4.5 w-4.5 text-teal-600" /> WalkEstate Sri Lanka
              </div>
              <p className="leading-relaxed">
                Transforming property transactions with trustworthy direct-owner verified listings and immersive walkable AI depth room plans.
              </p>
              <div className="text-[10px] text-gray-400">
                © {new Date().getFullYear()} WalkEstate Inc. All rights reserved.
              </div>
            </div>

            <div className="space-y-2">
              <h4 className="font-bold text-gray-900">Sri Lankan Suburbs</h4>
              <ul className="space-y-1 text-gray-450">
                <li>Colombo 03 / Colombo 07</li>
                <li>Malabe (Thalahena / Kaduwela Access)</li>
                <li>Kottawa Highway Zone</li>
                <li>Maharagama Lake Residencies</li>
              </ul>
            </div>

            <div className="space-y-2">
              <h4 className="font-bold text-gray-900">Core Services</h4>
              <ul className="space-y-1 text-gray-450 col-span-2">
                <li>3D Architectural depth scan</li>
                <li>Checked Owner legal deed verification</li>
                <li>Direct WhatsApp lead routing</li>
                <li>Lawyer Title Certification</li>
              </ul>
            </div>

            <div className="space-y-3 bg-teal-50/50 p-4 rounded-2xl border border-teal-100 h-fit text-teal-950">
              <h4 className="font-bold text-teal-850 flex items-center gap-1">
                <Sparkles className="h-4 w-4" /> Commission Saving
              </h4>
              <p className="leading-relaxed">
                By bypassing traditional 35 brokers on typical Rs. 4 Crore homes, you preserve over <strong>Rs. 1,200,000 LKR</strong> of your private family wealth.
              </p>
            </div>
          </div>
        </footer>
      )}
    </div>
  );
}
