import React, { useState } from 'react';
import { Sparkles, ArrowRight, ShieldCheck, HelpCircle, ArrowUpRight, DollarSign, Video, Users, MapPin, Check } from 'lucide-react';
import { PropertyListing, AppLanguage } from '../types';
import { translations } from '../data/translations';
import { formatLKR, PriceTag, AIWalkableTourBadge, TrustBadge } from './SharedComponents';

interface LandingPageProps {
  currentLang: AppLanguage;
  featuredListings: PropertyListing[];
  onNavigateToSearch: () => void;
  onNavigateToDetails: (id: string) => void;
  onNavigateToListProperty: () => void;
  onNavigateToPricing: () => void;
  onNavigateToTour: (tourId: string) => void;
}

export const LandingPage: React.FC<LandingPageProps> = ({
  currentLang,
  featuredListings,
  onNavigateToSearch,
  onNavigateToDetails,
  onNavigateToListProperty,
  onNavigateToPricing,
  onNavigateToTour
}) => {
  const t = translations[currentLang] || translations.en;
  
  // Commission Saving Calculator states
  const [calculatorPrice, setCalculatorPrice] = useState<number>(35000000); // Default 35M LKR
  const savedCommission = calculatorPrice * 0.03; // Typical 3% real estate agency fee in SL

  return (
    <div className="space-y-10 pb-16">
      {/* 1. Hero Section */}
      <section className="relative bg-linear-to-b from-slate-50 via-white to-white py-12 sm:py-16 rounded-lg border border-slate-200 overflow-hidden mx-2 sm:mx-6">
        {/* Subtle Decorative Grid Pattern */}
        <div className="absolute inset-0 opacity-[0.03] bg-[radial-gradient(#0d9488_1px,transparent_1px)] [background-size:16px_16px] pointer-events-none"></div>

        <div className="max-w-5xl mx-auto px-6 text-center space-y-4 relative">
          <div className="inline-flex items-center gap-1 bg-teal-50 border border-teal-100 px-2.5 py-0.5 rounded text-teal-800 text-[11px] font-bold shadow-xs">
            <Sparkles className="h-3 w-3 text-teal-650" />
            <span>Sri Lanka's 1st Seller-Direct Virtual Real Estate Hub</span>
          </div>

          <h1 className="text-2xl sm:text-4xl font-extrabold tracking-tight text-slate-900 max-w-4xl mx-auto leading-tight sm:leading-none">
            {currentLang === 'en' ? (
              <>Sell Your Property <span className="text-teal-650">Directly</span> With AI Walkable Tours</>
            ) : currentLang === 'si' ? (
              <>අයිතිකරුගෙන්ම සෘජුවම <span className="text-teal-650 font-bold">AI ත්‍රිමාණ සජීවී ඇවිදීම</span> සමඟින් නිවසක් විකුණා ගන්න</>
            ) : (
              <>உங்கள் சொத்தை <span className="text-teal-650 font-bold">AI 3D சுற்றுப்பயணத்துடன்</span> நேரடியாக விற்றுவிடுங்கள்</>
            )}
          </h1>

          <p className="text-xs sm:text-sm text-slate-500 max-w-2xl mx-auto leading-relaxed font-sans">
            {t.commissionSaving} Record a normal video walking through rooms. Our AI compiles a perfect walkthrough so buyers stroll inside digitally from Colombo to Galle.
          </p>

          <div className="flex flex-col sm:flex-row items-center justify-center gap-2 pt-2">
            <button
              onClick={onNavigateToListProperty}
              className="w-full sm:w-auto px-5 py-2.5 bg-teal-600 hover:bg-teal-700 text-white font-bold text-xs rounded flex items-center justify-center gap-2 transition-all shadow-md shadow-teal-700/10 cursor-pointer active:scale-[0.98]"
            >
              <span>{t.listProperty}</span>
              <ArrowRight className="h-4 w-4" />
            </button>
            <button
              onClick={onNavigateToSearch}
              className="w-full sm:w-auto px-5 py-2.5 bg-slate-900 hover:bg-slate-800 text-white font-bold text-xs rounded flex items-center justify-center gap-2 transition-all cursor-pointer active:scale-[0.98]"
            >
              <span>{t.exploreTours}</span>
              <ArrowUpRight className="h-4 w-4" />
            </button>
          </div>

          <div className="pt-4 flex flex-wrap justify-center items-center gap-y-2 gap-x-6 text-[11px] text-slate-400">
            <span className="flex items-center gap-1"><ShieldCheck className="h-3.5 w-3.5 text-teal-600" /> No Hidden Commissions</span>
            <span className="flex items-center gap-1"><ShieldCheck className="h-3.5 w-3.5 text-teal-600" /> Phone & Document Checked</span>
            <span className="flex items-center gap-1"><ShieldCheck className="h-3.5 w-3.5 text-teal-600" /> 1-Click WhatsApp Leads</span>
          </div>
        </div>
      </section>

      {/* 2. Interactive Commission Calculator */}
      <section className="max-w-4xl mx-auto px-4">
        <div className="bg-teal-950 text-white rounded-lg p-5 shadow-md border border-teal-800 space-y-4">
          <div className="space-y-0.5">
            <h3 className="text-base font-bold text-teal-100 flex items-center gap-1.5">
              <DollarSign className="h-4.5 w-4.5 text-teal-400" />
              {t.savingCalculator}
            </h3>
            <p className="text-[11px] text-teal-200/80 leading-relaxed">
              {t.savingCalculatorSub} Sri Lankan agency fees average 3% of the transaction value.
            </p>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 gap-6 items-center pt-1 animate-fadeIn">
            <div className="space-y-3">
              <div className="flex justify-between items-center text-[11px] font-bold font-mono text-teal-200">
                <span>{t.propertyPrice}:</span>
                <span className="text-xs text-teal-300 font-bold">{formatLKR(calculatorPrice)}</span>
              </div>
              <input
                type="range"
                min={5000000}
                max={150000000}
                step={500000}
                value={calculatorPrice}
                onChange={e => setCalculatorPrice(Number(e.target.value))}
                className="w-full h-1 bg-teal-900 rounded-lg appearance-none cursor-pointer"
              />
              <div className="flex justify-between text-[10px] text-teal-300/60 font-mono">
                <span>Rs. 50 Lakhs</span>
                <span>Rs. 15 Crores</span>
              </div>
            </div>

            <div className="bg-teal-900/40 p-4 rounded-2xl border border-teal-800 text-center space-y-2">
              <span className="text-[11px] uppercase tracking-wider text-teal-300 font-bold">{t.brokerCommission}</span>
              <p className="text-2xl sm:text-3xl font-mono font-bold text-teal-200">
                {formatLKR(savedCommission)}
              </p>
              <p className="text-[10px] text-teal-200/60">
                Keep 100% of your hard-earned money. List on WalkEstate for a single flat fee starting from Rs. 14,500 LKR!
              </p>
            </div>
          </div>
        </div>
      </section>

      {/* 3. Featured AI Tours */}
      <section className="max-w-6xl mx-auto px-6 space-y-8">
        <div className="flex flex-col sm:flex-row sm:items-end justify-between gap-4 border-b border-gray-100 pb-4">
          <div className="space-y-1">
            <h2 className="text-2xl font-display font-medium text-gray-950">Walk Virtually Inside Sri Lankan Homes</h2>
            <p className="text-xs text-gray-500 leading-relaxed">Featured direct listings with validated real property titles and interactive AI walkthrough routes.</p>
          </div>
          <button
            onClick={onNavigateToSearch}
            className="text-xs bg-teal-50 hover:bg-teal-100 text-teal-850 px-4 py-2 rounded-lg font-semibold flex items-center gap-1 shrink-0 self-start sm:self-auto cursor-pointer"
          >
            <span>Browse All Listings ({featuredListings.length})</span>
            <ArrowRight className="h-3.5 w-3.5" />
          </button>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
          {featuredListings.filter(l => l.walkTourEnabled).slice(0, 3).map(property => (
            <div
              key={property.id}
              className="bg-white border border-gray-100 rounded-2xl p-4 shadow-xs hover:shadow-md transition-all flex flex-col justify-between group overflow-hidden"
            >
              <div className="space-y-3">
                {/* Image Gallery Mockup */}
                <div className="relative rounded-xl overflow-hidden h-44 bg-gray-100">
                  <img
                    src={property.images[0]}
                    alt={property.title}
                    referrerPolicy="no-referrer"
                    className="w-full h-full object-cover group-hover:scale-102 transition-transform duration-500"
                  />
                  <div className="absolute top-2 left-2 flex flex-col gap-1.5 items-start">
                    <AIWalkableTourBadge />
                    {property.verifiedOwner && (
                      <span className="bg-teal-700/90 text-white text-[10px] px-2 py-0.5 rounded font-semibold backdrop-blur-xs">
                        Owner Verified
                      </span>
                    )}
                  </div>
                </div>

                <div className="space-y-1">
                  <h4 className="font-display font-semibold text-gray-950 text-sm sm:text-base truncate">
                    {property.title}
                  </h4>
                  <p className="text-xs text-gray-500 flex items-center gap-1">
                    <MapPin className="h-3.5 w-3.5 text-rose-500" />
                    <span>{property.location.area}, {property.location.city} ({property.location.district})</span>
                  </p>
                </div>

                {/* Property Stats */}
                <div className="grid grid-cols-3 gap-2 py-2 border-y border-gray-50 text-[10px] text-gray-500">
                  {property.bedrooms && (
                    <div className="text-center font-medium bg-gray-50 p-1.5 rounded-md">
                      <p className="text-gray-900 font-bold">{property.bedrooms} Beds</p>
                    </div>
                  )}
                  {property.bathrooms && (
                    <div className="text-center font-medium bg-gray-50 p-1.5 rounded-md">
                      <p className="text-gray-900 font-bold">{property.bathrooms} Baths</p>
                    </div>
                  )}
                  {property.landSizePerches ? (
                    <div className="text-center font-medium bg-gray-50 p-1.5 rounded-md">
                      <p className="text-gray-900 font-bold">{property.landSizePerches} Perch</p>
                    </div>
                  ) : property.floorAreaSqFt ? (
                    <div className="text-center font-medium bg-gray-50 p-1.5 rounded-md">
                      <p className="text-gray-900 font-bold">{property.floorAreaSqFt} Sq Ft</p>
                    </div>
                  ) : null}
                </div>
              </div>

              <div className="space-y-3 pt-3">
                <div className="flex items-center justify-between">
                  <PriceTag amount={property.priceLKR} saleOrRent={property.saleOrRent} />
                  <span className="text-[10px] text-emerald-800 font-bold bg-emerald-50 px-1.5 py-0.5 rounded">
                    Score: {property.trustScore}%
                  </span>
                </div>

                <div className="grid grid-cols-2 gap-2">
                  <button
                    onClick={() => onNavigateToDetails(property.id)}
                    className="bg-gray-50 hover:bg-teal-50 hover:text-teal-900 text-gray-700 text-xs py-2 rounded-lg font-medium transition-colors"
                  >
                    View Details
                  </button>

                  <button
                    onClick={() => {
                      if (property.walkTourUrl) {
                        onNavigateToTour(property.walkTourUrl);
                      }
                    }}
                    className="bg-teal-600 hover:bg-teal-700 text-white text-xs py-2 rounded-lg font-semibold flex items-center justify-center gap-1 transition-colors"
                  >
                    <Video className="h-3.5 w-3.5" /> Walk in 3D
                  </button>
                </div>
              </div>
            </div>
          ))}
        </div>
      </section>

      {/* 4. How It Works Section */}
      <section className="bg-gray-50 py-16 rounded-3xl mx-2 sm:mx-6 px-6">
        <div className="max-w-5xl mx-auto space-y-12">
          <div className="text-center space-y-2">
            <h2 className="text-xl sm:text-2xl font-display font-medium text-gray-950">{t.howItWorks}</h2>
            <p className="text-xs text-gray-500 max-w-lg mx-auto leading-relaxed">{t.howItWorksSub}</p>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-4 gap-6">
            <div className="bg-white p-5 rounded-2xl border border-gray-150 shadow-xs relative">
              <span className="absolute -top-4 left-4 bg-teal-600 text-white text-xs font-bold px-2.5 py-1 rounded-full">Step 1</span>
              <div className="pt-2 space-y-2">
                <p className="text-sm font-semibold text-gray-900">{t.uploadDetails}</p>
                <p className="text-xs text-gray-500 leading-relaxed">{t.uploadDetailsDesc}</p>
              </div>
            </div>

            <div className="bg-white p-5 rounded-2xl border border-gray-150 shadow-xs relative">
              <span className="absolute -top-4 left-4 bg-teal-600 text-white text-xs font-bold px-2.5 py-1 rounded-full">Step 2</span>
              <div className="pt-2 space-y-2">
                <p className="text-sm font-semibold text-gray-900">{t.uploadVideo}</p>
                <p className="text-xs text-gray-500 leading-relaxed">{t.uploadVideoDesc}</p>
              </div>
            </div>

            <div className="bg-white p-5 rounded-2xl border border-gray-150 shadow-xs relative">
              <span className="absolute -top-4 left-4 bg-teal-600 text-white text-xs font-bold px-2.5 py-1 rounded-full">Step 3</span>
              <div className="pt-2 space-y-2">
                <p className="text-sm font-semibold text-gray-900">{t.generateTour}</p>
                <p className="text-xs text-gray-500 leading-relaxed">{t.generateTourDesc}</p>
              </div>
            </div>

            <div className="bg-white p-5 rounded-2xl border border-gray-150 shadow-xs relative">
              <span className="absolute -top-4 left-4 bg-teal-600 text-white text-xs font-bold px-2.5 py-1 rounded-full">Step 4</span>
              <div className="pt-2 space-y-2">
                <p className="text-sm font-semibold text-gray-900">{t.directContact}</p>
                <p className="text-xs text-gray-500 leading-relaxed">{t.directContactDesc}</p>
              </div>
            </div>
          </div>

          {/* Quick instructions for listing property owners */}
          <div className="bg-teal-900 text-white p-5 rounded-2xl border border-teal-800 flex flex-col sm:flex-row items-center justify-between gap-4">
            <div className="space-y-1">
              <p className="text-sm font-semibold text-teal-100 flex items-center gap-1.5">
                <Video className="h-4 w-4 text-teal-400" /> Walkthrough video setup checklist
              </p>
              <p className="text-xs text-teal-200/80 leading-relaxed">
                Walk slowly • Keep lights on • Show transitions • Keep kids and pets out of frame. We do the 3D depth baking!
              </p>
            </div>
            <button
              onClick={onNavigateToListProperty}
              className="bg-teal-600 hover:bg-teal-500 text-white font-medium text-xs px-4 py-2 rounded-lg whitespace-nowrap cursor-pointer transition-colors"
            >
              List Property & Try AI Tour
            </button>
          </div>
        </div>
      </section>

      {/* 5. Pricing Preview & Platform Guarantee */}
      <section className="max-w-5xl mx-auto px-6 grid grid-cols-1 md:grid-cols-2 gap-8 items-center">
        <div className="space-y-4">
          <span className="text-xs text-teal-650 font-bold uppercase tracking-widest">Our Promise</span>
          <h2 className="text-2xl font-display font-medium text-gray-950 leading-tight">
            Designed for Sri Lankan Homeowners, Not Agency Commissions
          </h2>
          <p className="text-xs text-gray-500 leading-relaxed">
            In Sri Lanka, broker fees can eat heavily into family estates or business expansion budgets. WalkEstate charges transparent, fixed, once-off fees. We do not intermediate funds. You talk directly, agree on terms, review land survey plans, and sign via standard attorney escrow channels.
          </p>

          <div className="space-y-3 pt-2">
            <div className="flex gap-2.5 items-start">
              <ShieldCheck className="h-4 w-4 text-teal-650 shrink-0 mt-0.5" />
              <p className="text-xs text-gray-700 leading-relaxed">
                <strong>100% Direct:</strong> Only genuine owners can list once their identity NIC and deed drafts are manually checked. No fake dual-posted broker listings.
              </p>
            </div>
            <div className="flex gap-2.5 items-start">
              <ShieldCheck className="h-4 w-4 text-teal-650 shrink-0 mt-0.5" />
              <p className="text-xs text-gray-700 leading-relaxed">
                <strong>Transparent 3D Modeling:</strong> Fully immersive photorealistic walkable tours baked within 24 hours of standard video file uploads.
              </p>
            </div>
          </div>
        </div>

        {/* Highlight Card */}
        <div className="bg-linear-to-tr from-teal-900 to-indigo-950 text-white rounded-3xl p-6 sm:p-8 space-y-6 border border-teal-800">
          <div className="space-y-1">
            <span className="text-[10px] text-teal-300 font-bold uppercase tracking-wider">Flat Listing Packages</span>
            <h3 className="text-lg font-display font-bold">Verified Listing + AI Walkable Tour</h3>
            <p className="text-xs text-teal-100/70">Bypass typical agency cost structure completely.</p>
          </div>

          <div className="flex items-baseline gap-1 font-mono">
            <span className="text-3xl font-bold text-teal-300">Rs. 14,500</span>
            <span className="text-xs text-teal-200/60 font-sans font-normal"> / one-off payment</span>
          </div>

          <ul className="space-y-2 text-xs text-teal-100/80 border-t border-teal-800/80 pt-4">
            <li className="flex items-center gap-2"><Check className="h-3.5 w-3.5 text-teal-400" /> Walkable 3D Tour (Google VR Style)</li>
            <li className="flex items-center gap-2"><Check className="h-3.5 w-3.5 text-teal-400" /> Checked Badge & Lawyer Approved draft tag</li>
            <li className="flex items-center gap-2"><Check className="h-3.5 w-3.5 text-teal-400" /> Unlimited WhatsApp Direct Client Leads</li>
            <li className="flex items-center gap-2"><Check className="h-3.5 w-3.5 text-teal-400" /> Up to 24 month active site presence</li>
          </ul>

          <button
            onClick={onNavigateToListProperty}
            className="w-full bg-teal-500 hover:bg-teal-400 text-white text-xs font-semibold py-2.5 rounded-xl transition-colors cursor-pointer"
          >
            Create Your Tour Listing Now
          </button>
        </div>
      </section>
    </div>
  );
};
