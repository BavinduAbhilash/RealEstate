import React, { useState } from 'react';
import { 
  Phone, CheckCircle, Video, Award, Clock, ArrowRight, ShieldCheck, 
  ShieldAlert, Eye, MessageSquare, Plus, Check, Play, Upload, Star, 
  MapPin, CheckSquare, Sparkles, CreditCard, AlertTriangle, RefreshCw
} from 'lucide-react';
import { PropertyListing, Lead, LeadStatus, TourJobStatus, AppLanguage, WalkTourStatus } from '../types';

// Let's format Sri Lankan Rupees (LKR) beautifully
export function formatLKR(amount: number): string {
  if (amount <= 0) {
    return 'Price on request';
  }
  if (amount >= 10000000) {
    return `Rs. ${(amount / 10000000).toFixed(1)} Crores (LKR)`;
  }
  if (amount >= 100000) {
    return `Rs. ${(amount / 100000).toFixed(1)} Lakhs (LKR)`;
  }
  return `Rs. ${amount.toLocaleString()} LKR`;
}

// 1. PriceTag
export const PriceTag: React.FC<{ amount: number; saleOrRent?: 'Sale' | 'Rent' }> = ({ amount, saleOrRent }) => {
  return (
    <div className="inline-flex items-center gap-1 font-mono text-xs bg-teal-50 text-teal-800 px-2 py-1 rounded border border-teal-100 font-bold shadow-xs">
      <span>{formatLKR(amount)}</span>
      {saleOrRent === 'Rent' && <span className="text-[10px] text-teal-600 font-sans font-normal">/mo</span>}
    </div>
  );
};

// 2. TrustBadge
export const TrustBadge: React.FC<{ score: number }> = ({ score }) => {
  const getColors = () => {
    if (score >= 90) return 'bg-teal-50 text-teal-850 border-teal-200';
    if (score >= 70) return 'bg-amber-50 text-amber-805 border-amber-200';
    return 'bg-rose-50 text-rose-800 border-rose-200';
  };

  return (
    <div className={`inline-flex items-center gap-1 px-2 py-0.5 rounded text-[11px] font-bold border ${getColors()}`}>
      <ShieldCheck className="h-3 w-3" />
      <span>WalkEstate Verified • {score}% Score</span>
    </div>
  );
};

// 3. AIWalkableTourBadge
export const AIWalkableTourBadge: React.FC<{ status?: WalkTourStatus; localVideoModel?: boolean }> = ({ status, localVideoModel = false }) => {
  if (status === 'quality_failed') {
    return (
      <div className="inline-flex items-center gap-1 bg-amber-500 text-slate-950 px-2 py-0.5 rounded text-[10px] font-bold uppercase tracking-wider">
        <AlertTriangle className="h-3 w-3" />
        <span>Failed 3D review</span>
      </div>
    );
  }

  return (
    <div className="inline-flex items-center gap-1 bg-teal-600 text-white px-2 py-0.5 rounded text-[10px] font-bold uppercase tracking-wider">
      <Sparkles className="h-3 w-3 animate-pulse" />
      <span>{localVideoModel ? 'Source Street View' : 'AI Tour'}</span>
    </div>
  );
};

// 4. VerificationStatusCard
export const VerificationStatusCard: React.FC<{ 
  listing: PropertyListing; 
  onTriggerSelfVerification?: () => void 
}> = ({ listing, onTriggerSelfVerification }) => {
  const { nicUploaded, deedUploaded, surveyPlanUploaded, utilityBillUploaded } = listing.documents;
  
  return (
    <div className="bg-white border border-slate-200 rounded-lg p-4 shadow-sm">
      <div className="flex items-center justify-between mb-3">
        <h4 className="text-xs font-bold uppercase tracking-wider text-slate-800 flex items-center gap-1">
          <Award className="h-4 w-4 text-teal-650" />
          Verify Ownership
        </h4>
        <span className={`px-2 py-0.5 rounded text-[10px] font-bold uppercase ${listing.verifiedOwner ? 'bg-teal-650 text-white' : 'bg-amber-550 text-white'}`}>
          {listing.verifiedOwner ? 'Verified Direct' : 'Pending Verification'}
        </span>
      </div>

      <p className="text-[11px] text-slate-500 mb-3 leading-relaxed">
        WalkEstate maintains 100% genuine properties by requesting standard Sri Lankan verification documents.
      </p>

      <div className="grid grid-cols-2 gap-2 text-[11px] mb-3">
        <div className={`p-2 rounded border flex items-center gap-2 ${nicUploaded ? 'bg-teal-50/50 border-teal-100 text-teal-850' : 'bg-slate-50 border-slate-205 text-slate-400'}`}>
          {nicUploaded ? <CheckCircle className="h-4 w-4 text-teal-650" /> : <Clock className="h-4 w-4" />}
          <div>
            <p className="font-bold">NIC / Passport</p>
            <p className="text-[9px] text-slate-400">{nicUploaded ? 'Verified' : 'Pending'}</p>
          </div>
        </div>

        <div className={`p-2 rounded border flex items-center gap-2 ${deedUploaded ? 'bg-teal-50/50 border-teal-100 text-teal-850' : 'bg-slate-50 border-slate-205 text-slate-400'}`}>
          {deedUploaded ? <CheckCircle className="h-4 w-4 text-teal-650" /> : <Clock className="h-4 w-4" />}
          <div>
            <p className="font-bold">Property Deed (ඔප්පුව)</p>
            <p className="text-[9px] text-slate-400">{deedUploaded ? 'Verified' : 'Pending'}</p>
          </div>
        </div>

        <div className={`p-2 rounded border flex items-center gap-2 ${surveyPlanUploaded ? 'bg-teal-50/50 border-teal-100 text-teal-850' : 'bg-slate-50 border-slate-205 text-slate-400'}`}>
          {surveyPlanUploaded ? <CheckCircle className="h-4 w-4 text-teal-650" /> : <Clock className="h-4 w-4" />}
          <div>
            <p className="font-bold">Survey Plan (පිඹුර)</p>
            <p className="text-[9px] text-slate-400">{surveyPlanUploaded ? 'Verified' : 'Pending'}</p>
          </div>
        </div>

        <div className={`p-2 rounded border flex items-center gap-2 ${utilityBillUploaded ? 'bg-teal-50/50 border-teal-100 text-teal-850' : 'bg-slate-50 border-slate-205 text-slate-400'}`}>
          {utilityBillUploaded ? <CheckCircle className="h-4 w-4 text-teal-650" /> : <Clock className="h-4 w-4" />}
          <div>
            <p className="font-bold">Utility Check</p>
            <p className="text-[9px] text-slate-400">{utilityBillUploaded ? 'Verified' : 'Pending'}</p>
          </div>
        </div>
      </div>

      {onTriggerSelfVerification && !listing.verifiedOwner && (
        <button 
          onClick={onTriggerSelfVerification}
          className="w-full text-center text-xs py-1.5 bg-slate-900 hover:bg-slate-850 text-white font-bold rounded transition-colors"
        >
          Verify This Property Now
        </button>
      )}
    </div>
  );
};

// 5. UploadDropzone
export interface UploadProps {
  label: string;
  subLabel: string;
  acceptTypes: string;
  onUploadSimulated: (filename: string) => void;
  iconType?: 'image' | 'video' | 'doc';
}
export const UploadDropzone: React.FC<UploadProps> = ({ label, subLabel, acceptTypes, onUploadSimulated, iconType = 'image' }) => {
  const [uploading, setUploading] = useState(false);
  const [fileName, setFileName] = useState('');

  const handleSimulate = (e: React.ChangeEvent<HTMLInputElement>) => {
    if (e.target.files && e.target.files[0]) {
      const file = e.target.files[0];
      setUploading(true);
      setFileName(file.name);
      setTimeout(() => {
        setUploading(false);
        onUploadSimulated(file.name);
      }, 1500);
    }
  };

  return (
    <div className="border-2 border-dashed border-gray-200 hover:border-teal-500 bg-gray-50 hover:bg-teal-50/20 rounded-2xl p-6 text-center transition-all relative">
      <input 
        type="file" 
        accept={acceptTypes} 
        onChange={handleSimulate}
        className="absolute inset-0 w-full h-full opacity-0 cursor-pointer" 
      />
      
      <div className="flex flex-col items-center justify-center gap-2">
        <div className="bg-white p-3 rounded-full shadow-xs text-gray-400">
          {iconType === 'video' ? <Video className="h-6 w-6 text-indigo-500" /> : <Upload className="h-6 w-6 text-teal-600" />}
        </div>
        
        {uploading ? (
          <div className="space-y-1">
            <span className="flex items-center gap-1.5 text-xs text-teal-600 font-medium">
              <RefreshCw className="h-3.5 w-3.5 animate-spin" /> Uploading {fileName}...
            </span>
            <div className="w-48 bg-gray-200 h-1 rounded-full overflow-hidden mx-auto">
              <div className="bg-teal-600 h-1 animate-[shimmer_1.5s_infinite]" style={{ width: '80%' }}></div>
            </div>
          </div>
        ) : fileName ? (
          <div className="space-y-1">
            <p className="text-xs text-emerald-700 font-medium flex items-center justify-center gap-1">
              <CheckCircle className="h-4 w-4" /> Successfully Loaded {fileName}
            </p>
            <p className="text-[10px] text-gray-500">Tap again to change files</p>
          </div>
        ) : (
          <div>
            <p className="text-sm font-semibold text-gray-800">{label}</p>
            <p className="text-xs text-gray-500 mt-1">{subLabel}</p>
            <p className="text-[10px] text-gray-400 mt-2">Supports {acceptTypes} files up to 250MB</p>
          </div>
        )}
      </div>
    </div>
  );
};

// 6. ProcessingTimeline
export const ProcessingTimeline: React.FC<{ currentStatus: TourJobStatus }> = ({ currentStatus }) => {
  const steps: { label: TourJobStatus; desc: string }[] = [
    { label: 'Video Uploaded', desc: 'Raw walkthrough video recorded and saved' },
    { label: 'Quality Checking', desc: 'Checking for blur, high motion vector shake & room lighting' },
    { label: 'Payment Successful', desc: 'Service invoice processed successfully' },
    { label: 'Creating 3D Model', desc: 'AI Neural Radiance Reconstruction running in background' },
    { label: 'Generating Walking Points', desc: 'Baking physical Street-View step arrows' },
    { label: 'Published', desc: 'Immersive tour live for potential Sri Lankan buyers' }
  ];

  const getStepIndex = (status: TourJobStatus) => {
    if (status === 'Failed') return -1;
    if (status === 'Payment Required') return 1;
    
    const index = steps.findIndex(s => s.label === status);
    if (index !== -1) return index;
    
    // Fallback approximations
    if (status === 'Queued for Reconstruction') return 3;
    if (status === 'Generating Walking Points' || status === 'Creating Room Labels') return 4;
    if (status === 'Ready for Preview') return 5;
    return 0;
  };

  const currentIndex = getStepIndex(currentStatus);

  return (
    <div className="relative border-l-2 border-gray-100 ml-4 pl-6 space-y-6">
      {steps.map((step, idx) => {
        const isCompleted = currentIndex >= idx && currentIndex !== -1;
        const isCurrent = currentStatus === step.label || (idx === 3 && currentStatus === 'Queued for Reconstruction') || (idx === 4 && (currentStatus === 'Creating Room Labels' || currentStatus === 'Generating Walking Points'));
        
        return (
          <div key={idx} className="relative">
            {/* Circle Node */}
            <span className={`absolute -left-[31px] top-1 flex h-5 w-5 items-center justify-center rounded-full ring-4 ring-white text-[10px] font-bold ${
              isCompleted 
                ? 'bg-teal-600 text-white' 
                : 'bg-gray-100 text-gray-400 border border-gray-200'
            }`}>
              {isCompleted ? <Check className="h-3 w-3" /> : idx + 1}
            </span>

            <div className="space-y-0.5">
              <h5 className={`text-xs font-semibold ${isCurrent ? 'text-teal-700 font-bold' : isCompleted ? 'text-gray-800' : 'text-gray-400'}`}>
                {step.label}
                {isCurrent && <span className="ml-2 text-[10px] bg-teal-100 text-teal-800 px-1.5 py-0.2 rounded animate-pulse">Running</span>}
              </h5>
              <p className="text-[10px] text-gray-500 leading-relaxed">{step.desc}</p>
            </div>
          </div>
        );
      })}
    </div>
  );
};

// 7. PaymentSummaryCard
export interface PaymentSummaryCardProps {
  items: { name: string; price: number }[];
  onPayTriggered: (provider: 'PayHere' | 'WEBXPAY') => void;
}
export const PaymentSummaryCard: React.FC<PaymentSummaryCardProps> = ({ items, onPayTriggered }) => {
  const subtotal = items.reduce((sum, item) => sum + item.price, 0);
  const taxLKR = subtotal * 0.02; // Simple 2% technology levy
  const totalLKR = subtotal + taxLKR;

  return (
    <div className="bg-white border border-gray-100 rounded-2xl p-6 shadow-sm">
      <h3 className="font-semibold text-gray-900 border-b border-gray-100 pb-3 mb-4">Invoice Summary</h3>
      
      <div className="space-y-3 mb-4">
        {items.map((item, idx) => (
          <div key={idx} className="flex justify-between text-xs text-gray-600">
            <span>{item.name}</span>
            <span className="font-mono">{formatLKR(item.price)}</span>
          </div>
        ))}
        
        <div className="flex justify-between text-xs text-gray-500 border-t border-gray-100 pt-3">
          <span>Technology & Service Levy (2%)</span>
          <span className="font-mono">{formatLKR(taxLKR)}</span>
        </div>

        <div className="flex justify-between text-sm font-bold text-gray-950 border-t border-gray-100 pt-3">
          <span>Total Platform Fees</span>
          <span className="font-mono text-teal-600">{formatLKR(totalLKR)}</span>
        </div>
      </div>

      <p className="text-[10px] text-gray-400 mb-6 leading-relaxed">
        * No monthly recurring subscription fees. WalkEstate charges a single flat fee for AI Tour compilation and verification badge activation. Secured via local LKR payment aggregators.
      </p>

      <div className="space-y-3">
        <button 
          onClick={() => onPayTriggered('PayHere')}
          className="w-full py-2.5 bg-sky-600 hover:bg-sky-700 text-white font-medium text-xs rounded-xl flex items-center justify-center gap-2 transition-transform active:scale-[0.98]"
        >
          <CreditCard className="h-4 w-4" />
          Pay securely with PayHere (LKR Card/Genie/EzCash)
        </button>

        <button 
          onClick={() => onPayTriggered('WEBXPAY')}
          className="w-full py-2.5 bg-yellow-600 hover:bg-yellow-700 text-white font-medium text-xs rounded-xl flex items-center justify-center gap-2 transition-transform active:scale-[0.98]"
        >
          <CreditCard className="h-4 w-4" />
          Pay via WEBXPAY gateway (Frimi/LankaQR)
        </button>
      </div>

      <div className="mt-4 flex items-center justify-center gap-4 text-[10px] text-gray-400">
        <span className="flex items-center gap-1"><ShieldCheck className="h-3 w-3 text-teal-600" /> SECURED SEC SSL</span>
        <span>•</span>
        <span>LKR Settlements Only</span>
      </div>
    </div>
  );
};

// 8. LeadCard
export const LeadCard: React.FC<{ 
  lead: Lead; 
  onStatusChange: (leadId: string, newStatus: LeadStatus) => void;
  onSaveNotes: (leadId: string, notes: string) => void;
}> = ({ lead, onStatusChange, onSaveNotes }) => {
  const [editingNotes, setEditingNotes] = useState(false);
  const [draftNotes, setDraftNotes] = useState(lead.notes || '');

  const statuses: LeadStatus[] = ['New', 'Contacted', 'Visit Scheduled', 'Closed', 'Spam'];

  const statusColors = {
    'New': 'bg-indigo-50 text-indigo-700 border-indigo-200',
    'Contacted': 'bg-amber-50 text-amber-700 border-amber-200',
    'Visit Scheduled': 'bg-teal-50 text-teal-700 border-teal-200',
    'Closed': 'bg-gray-100 text-gray-700 border-gray-200',
    'Spam': 'bg-rose-50 text-rose-700 border-rose-200'
  };

  return (
    <div className="bg-white border border-gray-100 rounded-2xl p-5 shadow-xs flex flex-col md:flex-row justify-between gap-4">
      <div className="flex-1 space-y-2">
        <div className="flex items-center gap-2 flex-wrap">
          <h4 className="font-semibold text-gray-900">{lead.buyerName}</h4>
          <span className="text-[10px] text-gray-400 font-mono">{lead.date}</span>
          <span className={`px-2 py-0.5 rounded text-[10px] font-semibold border ${statusColors[lead.status]}`}>
            {lead.status}
          </span>
        </div>

        <p className="text-xs text-gray-500 font-medium">Interested in: <span className="text-gray-800 font-semibold">{lead.propertyTitle}</span></p>

        <p className="text-xs text-gray-700 bg-gray-50 p-3 rounded-lg leading-relaxed italic">
          "{lead.message}"
        </p>

        <div className="text-[11px] space-y-1">
          <p className="text-gray-500">Email: <span className="font-mono text-gray-800">{lead.buyerEmail}</span></p>
          <p className="text-gray-500">Phone: <span className="font-mono text-gray-800">{lead.buyerPhone}</span></p>
        </div>

        {/* Notes portion */}
        <div className="pt-2 border-t border-gray-50">
          {editingNotes ? (
            <div className="space-y-1.5">
              <textarea 
                className="w-full text-xs p-2 border border-gray-200 rounded-lg focus:ring-1 focus:ring-teal-500"
                rows={2}
                value={draftNotes}
                onChange={e => setDraftNotes(e.target.value)}
                placeholder="Add private follow up logs (e.g. Call scheduled at 5pm)"
              />
              <div className="flex gap-2">
                <button 
                  onClick={() => {
                    onSaveNotes(lead.id, draftNotes);
                    setEditingNotes(false);
                  }}
                  className="bg-teal-600 text-white text-[10px] px-2.5 py-1 rounded hover:bg-teal-700"
                >
                  Save Private Log
                </button>
                <button 
                  onClick={() => setEditingNotes(false)}
                  className="text-gray-400 text-[10px] px-2.5 py-1 hover:bg-gray-50 rounded"
                >
                  Cancel
                </button>
              </div>
            </div>
          ) : (
            <div className="flex justify-between items-center gap-4 bg-yellow-50/50 p-2 rounded border border-yellow-100">
              <span className="text-[10px] text-amber-900 leading-relaxed">
                <strong>Internal Note:</strong> {lead.notes || 'No private notes saved yet.'}
              </span>
              <button 
                onClick={() => setEditingNotes(true)}
                className="text-xs text-teal-600 hover:text-teal-800 font-medium shrink-0"
              >
                Edit Log
              </button>
            </div>
          )}
        </div>
      </div>

      <div className="flex md:flex-col justify-end items-stretch gap-2 shrink-0 md:w-48">
        <label className="text-[10px] text-gray-400 block md:text-right font-medium">Update Lead Status</label>
        <select 
          value={lead.status}
          onChange={e => onStatusChange(lead.id, e.target.value as LeadStatus)}
          className="text-xs p-1.5 border border-gray-200 rounded-lg bg-white"
        >
          {statuses.map(s => (
            <option key={s} value={s}>{s}</option>
          ))}
        </select>

        {/* WhatsApp Button */}
        <a 
          href={`https://wa.me/${lead.buyerPhone.replace('0', '94')}`}
          target="_blank"
          rel="noopener noreferrer"
          className="bg-emerald-600 hover:bg-emerald-700 text-white text-xs py-2 px-3 rounded-lg font-medium flex items-center justify-center gap-1 transition-colors text-center"
        >
          <Phone className="h-3 w-3" /> Connect on WhatsApp
        </a>

        {/* Phone dial */}
        <a 
          href={`tel:${lead.buyerPhone}`}
          className="border border-gray-200 hover:bg-gray-50 text-gray-700 text-xs py-1.5 px-3 rounded-lg font-medium flex items-center justify-center gap-1 transition-colors text-center"
        >
          Direct Call
        </a>
      </div>
    </div>
  );
};

// 9. WhatsAppButton
export const WhatsAppButton: React.FC<{ phone: string; messageText?: string; label?: string }> = ({ phone, messageText, label = 'Chat on WhatsApp' }) => {
  const formattedPhone = phone.replace('+94', '94').replace(/\s+/g, '');
  const url = `https://wa.me/${formattedPhone}?text=${encodeURIComponent(messageText || 'Hello, I saw your listing on WalkEstate and would like more details.')}`;
  
  return (
    <a 
      href={url}
      target="_blank"
      rel="no-referrer"
      className="inline-flex items-center justify-center gap-2 bg-emerald-600 hover:bg-emerald-700 text-white font-medium text-xs sm:text-sm px-4 py-2 rounded-xl shadow-xs transition-transform active:scale-[0.98]"
    >
      <Phone className="h-4 w-4" />
      <span>{label}</span>
    </a>
  );
};

// 10. LanguageSwitcher
export const LanguageSwitcher: React.FC<{ currentLang: AppLanguage; onChangeLang: (lang: AppLanguage) => void }> = ({ currentLang, onChangeLang }) => {
  return (
    <div className="flex items-center gap-2 px-3 py-1 bg-slate-100 border border-slate-200 rounded-full text-xs font-semibold text-slate-700 cursor-pointer shadow-xs shrink-0">
      <button 
        onClick={() => onChangeLang('en')} 
        className={`${currentLang === 'en' ? 'text-teal-600 font-bold' : 'opacity-60 hover:opacity-100'}`}
      >
        EN
      </button>
      <span className="text-slate-300">|</span>
      <button 
        onClick={() => onChangeLang('si')} 
        className={`${currentLang === 'si' ? 'text-teal-600 font-bold' : 'opacity-60 hover:opacity-100'}`}
      >
        සි
      </button>
      <span className="text-slate-300">|</span>
      <button 
        onClick={() => onChangeLang('ta')} 
        className={`${currentLang === 'ta' ? 'text-teal-600 font-bold' : 'opacity-60 hover:opacity-100'}`}
      >
        த
      </button>
    </div>
  );
};

// 11. EmptyState
export const EmptyState: React.FC<{ title: string; desc: string; buttonLabel?: string; onAction?: () => void }> = ({ title, desc, buttonLabel, onAction }) => {
  return (
    <div className="flex flex-col items-center justify-center p-8 text-center bg-gray-50 rounded-2xl border border-gray-100 max-w-md mx-auto my-6">
      <div className="bg-white p-3 rounded-full text-gray-300 shadow-xs mb-3">
        <Sparkles className="h-6 w-6 text-indigo-400" />
      </div>
      <p className="text-sm font-semibold text-gray-800">{title}</p>
      <p className="text-xs text-gray-500 mt-1 mb-4 leading-relaxed">{desc}</p>
      {buttonLabel && onAction && (
        <button 
          onClick={onAction}
          className="bg-teal-600 hover:bg-teal-700 text-white font-medium text-xs px-4 py-2 rounded-lg transition-colors"
        >
          {buttonLabel}
        </button>
      )}
    </div>
  );
};

// 12. LoadingState
export const LoadingState: React.FC<{ message?: string }> = ({ message = 'Reconstructing coordinates and baking lightmaps...' }) => {
  return (
    <div className="flex flex-col items-center justify-center p-12 text-center min-h-[250px]">
      <div className="h-8 w-8 rounded-full border-2 border-teal-600 border-t-transparent animate-spin mb-3"></div>
      <p className="text-xs font-semibold text-gray-800 animate-pulse">{message}</p>
      <p className="text-[10px] text-gray-400 mt-1">This takes only few seconds on modern local preview environments</p>
    </div>
  );
};

// 13. ErrorState
export const ErrorState: React.FC<{ title: string; message: string; onRetry?: () => void }> = ({ title, message, onRetry }) => {
  return (
    <div className="p-6 bg-red-50 border border-red-100 rounded-2xl text-center max-w-md mx-auto my-6">
      <div className="bg-red-100 text-red-700 rounded-full h-10 w-10 flex items-center justify-center mx-auto mb-3">
        <AlertTriangle className="h-5 w-5" />
      </div>
      <h4 className="text-sm font-semibold text-red-900">{title}</h4>
      <p className="text-xs text-red-700 mt-1 mb-4 leading-relaxed">{message}</p>
      {onRetry && (
        <button 
          onClick={onRetry}
          className="bg-red-600 hover:bg-red-700 text-white font-medium text-xs px-4 py-1.5 rounded-lg transition-colors"
        >
          Try Again
        </button>
      )}
    </div>
  );
};
