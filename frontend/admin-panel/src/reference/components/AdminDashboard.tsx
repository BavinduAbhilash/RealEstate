import React, { useState } from 'react';
import { 
  Users, Building, CheckCircle, AlertTriangle, Video, DollarSign,
  Activity, ArrowRight, ShieldCheck, FileText, Trash2, Edit3, Settings,
  RotateCcw, Eye, Play, X, Compass, BarChart, Server, Database
} from 'lucide-react';
import { PropertyListing, TourJob, PlatformPayment, ListingStatus, TourJobStatus, PaymentStatus } from '../types';
import { formatLKR } from './SharedComponents';

interface AdminDashboardProps {
  listings: PropertyListing[];
  tourJobs: TourJob[];
  payments: PlatformPayment[];
  onReviewListing: (id: string, status: 'Pending' | 'Approved' | 'Rejected' | 'Live') => void;
  onRetryTourJob: (id: string) => void;
  onCancelTourJob: (id: string) => void;
  onRefundPayment: (id: string) => void;
  onCreditOwner: (ownerId: string, amount: number) => void;
}

export const AdminDashboard: React.FC<AdminDashboardProps> = ({
  listings,
  tourJobs,
  payments,
  onReviewListing,
  onRetryTourJob,
  onCancelTourJob,
  onRefundPayment,
  onCreditOwner
}) => {
  const [activeTab, setActiveTab] = useState<'overview' | 'listings' | 'verification' | 'tours' | 'payments' | 'audit'>('overview');
  
  // Selected property index for full inspection detail view modal
  const [selectedListingId, setSelectedListingId] = useState<string | null>(null);
  const [adminMemo, setAdminMemo] = useState('Documents look consistent. Verified deed with local land registry book 432.');

  // System statistics derived live
  const totalUsers = 42; 
  const totalListingsCount = listings.length;
  const pendingListingsCount = listings.filter(l => l.status === 'Pending').length;
  const pendingVerificationsCount = listings.filter(l => !l.verifiedOwner && (l.documents.nicUploaded || l.documents.deedUploaded)).length;
  const failedJobsCount = tourJobs.filter(j => j.status === 'Failed').length;
  const paymentsToday = payments.reduce((sum, p) => p.status === 'Completed' ? sum + p.amountLKR : sum, 0);
  const reconstructionSuccessRate = 89.2; // % mock success rate of our Gaussion Slpat pipelines

  // Detailed mockup of audit events logs
  const [auditLogs, setAuditLogs] = useState<{ id: string; event: string; user: string; ip: string; date: string }[]>([
    { id: 'log-1', event: 'Approved property listing Modern Eco House Malabe (prop-1)', user: 'admin.dilshan@walkestate.lk', ip: '192.168.1.15', date: '2026-06-17 09:12' },
    { id: 'log-2', event: 'Reconstruction model compiled via WalkEstate Engine v12 (job-102)', user: 'sys_daemon_ai', ip: '10.0.4.12', date: '2026-06-16 10:15' },
    { id: 'log-3', event: 'Refunded subscription payment ref pay-201', user: 'admin.dilshan@walkestate.lk', ip: '192.168.1.15', date: '2026-06-15 14:02' },
    { id: 'log-4', event: 'Initiated manual deed verify queue check for property prop-4', user: 'admin.gihan@walkestate.lk', ip: '192.168.20.4', date: '2026-06-14 11:30' }
  ]);

  const activeListingObj = listings.find(l => l.id === selectedListingId);

  const handleActionListing = (id: string, status: 'Pending' | 'Approved' | 'Rejected' | 'Live') => {
    onReviewListing(id, status);
    
    // Log target event
    const newLog = {
      id: `log-${Date.now()}`,
      event: `Changed status of property ${id} to ${status}. Admin notes: "${adminMemo}"`,
      user: 'admin.dilshan@walkestate.lk',
      ip: '192.168.1.15',
      date: new Date().toISOString().substring(0, 16).replace('T', ' ')
    };
    setAuditLogs(prev => [newLog, ...prev]);
    setSelectedListingId(null);
  };

  const handleSimulateCredit = (ownerId: string, amount: number) => {
    onCreditOwner(ownerId, amount);
    alert(`Successfully credited Owner Account ${ownerId} with ${formatLKR(amount)} framework virtual balance!`);
  };

  return (
    <div className="walk-admin-dashboard flex flex-col lg:flex-row gap-6">
      {/* LEFT ADMIN RAIL */}
      <aside className="lg:w-56 shrink-0 bg-neutral-900 text-neutral-400 rounded-2xl p-4 space-y-1.5 flex flex-row lg:flex-col overflow-x-auto lg:overflow-x-visible">
        <div className="hidden lg:block px-3 py-2 text-[10px] font-bold text-neutral-500 uppercase tracking-wider">
          WalkEstate Control Panel
        </div>

        <button
          onClick={() => setActiveTab('overview')}
          className={`flex items-center gap-2 px-3 py-2 text-xs font-semibold rounded-xl w-full text-left whitespace-nowrap transition-colors ${
            activeTab === 'overview' ? 'bg-teal-600 text-white shadow-xs' : 'hover:bg-neutral-800 hover:text-white'
          }`}
        >
          <Activity className="h-4 w-4" />
          <span>General Overview</span>
        </button>

        <button
          onClick={() => setActiveTab('listings')}
          className={`flex items-center gap-2 px-3 py-2 text-xs font-semibold rounded-xl w-full text-left whitespace-nowrap transition-colors ${
            activeTab === 'listings' ? 'bg-teal-600 text-white shadow-xs' : 'hover:bg-neutral-800 hover:text-white'
          }`}
        >
          <Building className="h-4 w-4" />
          <span>Listings Audit ({pendingListingsCount})</span>
        </button>

        <button
          onClick={() => setActiveTab('verification')}
          className={`flex items-center gap-2 px-3 py-2 text-xs font-semibold rounded-xl w-full text-left whitespace-nowrap transition-colors ${
            activeTab === 'verification' ? 'bg-teal-600 text-white shadow-xs' : 'hover:bg-neutral-800 hover:text-white'
          }`}
        >
          <ShieldCheck className="h-4 w-4" />
          <span>Owners & Deeds ({pendingVerificationsCount})</span>
        </button>

        <button
          onClick={() => setActiveTab('tours')}
          className={`flex items-center gap-2 px-3 py-2 text-xs font-semibold rounded-xl w-full text-left whitespace-nowrap transition-colors ${
            activeTab === 'tours' ? 'bg-teal-600 text-white shadow-xs' : 'hover:bg-neutral-800 hover:text-white'
          }`}
        >
          <Video className="h-4 w-4" />
          <span>AI Reconstruction ({failedJobsCount} Fail)</span>
        </button>

        <button
          onClick={() => setActiveTab('payments')}
          className={`flex items-center gap-2 px-3 py-2 text-xs font-semibold rounded-xl w-full text-left whitespace-nowrap transition-colors ${
            activeTab === 'payments' ? 'bg-teal-600 text-white shadow-xs' : 'hover:bg-neutral-800 hover:text-white'
          }`}
        >
          <DollarSign className="h-4 w-4" />
          <span>Billing Ledger</span>
        </button>

        <button
          onClick={() => setActiveTab('audit')}
          className={`flex items-center gap-2 px-3 py-2 text-xs font-semibold rounded-xl w-full text-left whitespace-nowrap transition-colors ${
            activeTab === 'audit' ? 'bg-teal-600 text-white shadow-xs' : 'hover:bg-neutral-800 hover:text-white'
          }`}
        >
          <FileText className="h-4 w-4" />
          <span>Security Audit Trail</span>
        </button>
      </aside>

      {/* RIGHT SIDE ADMINISTRATIVE WORKSPACE */}
      <main className="flex-1 bg-white border border-gray-100 rounded-2xl p-6 shadow-2xs">
        {/* 1. COMPREHENSIVE STATS OVERVIEW */}
        {activeTab === 'overview' && (
          <div className="space-y-6">
            <div className="space-y-1">
              <span className="text-[10px] uppercase font-mono font-bold tracking-wider text-rose-500">WalkEstate Platform Central</span>
              <h2 className="text-xl font-display font-semibold text-gray-950">Administrative Control Terminal</h2>
            </div>

            {/* Core Stats Grid */}
            <div className="grid grid-cols-2 md:grid-cols-4 gap-4 text-xs">
              <div className="p-4 bg-gray-50 border rounded-xl space-y-1 text-center">
                <span className="text-[10px] text-gray-400 font-medium">Total platform registration</span>
                <p className="text-xl font-bold text-gray-900">{totalUsers} Users</p>
              </div>

              <div className="p-4 bg-orange-50 text-orange-900 border border-orange-100 rounded-xl space-y-1 text-center font-sans">
                <span className="text-[10px] text-orange-600 font-medium uppercase">Pending Audit reviews</span>
                <p className="text-xl font-bold text-gray-950">{pendingListingsCount} Pending</p>
              </div>

              <div className="p-4 bg-rose-50 text-rose-900 border border-rose-105 rounded-xl space-y-1 text-center font-sans">
                <span className="text-[10px] text-rose-600 font-medium uppercase">Failed AI scans</span>
                <p className="text-xl font-bold text-gray-950">{failedJobsCount} Failed</p>
              </div>

              <div className="p-4 bg-emerald-50 text-emerald-900 border border-emerald-100 rounded-xl space-y-1 text-center font-sans">
                <span className="text-[10px] text-emerald-600 font-medium uppercase">Payments processed today</span>
                <p className="text-xl font-bold text-teal-700 font-mono">{formatLKR(paymentsToday)}</p>
              </div>
            </div>

            {/* Auxiliary system health panel */}
            <div className="bg-neutral-900 text-white p-5 rounded-2xl border flex flex-col sm:flex-row justify-between items-center gap-4">
              <div className="space-y-1 text-center sm:text-left">
                <p className="text-sm font-semibold flex items-center justify-center sm:justify-start gap-1.5 text-teal-400">
                  <Server className="h-4 w-4" /> Gaussian Reconstruction Cluster Status: NORMAL
                </p>
                <p className="text-xs text-neutral-400 leading-relaxed font-sans max-w-lg">
                  Average compilation rendering speed is <strong>14.2 minutes per room layout bundle</strong>. Cluster load is 22%. 3D synthesis pipeline queue is currently empty.
                </p>
              </div>
              <div className="text-right shrink-0">
                <span className="text-[10px] text-gray-400 block font-bold uppercase">Success Ratio</span>
                <span className="text-xl font-bold font-mono text-teal-300">{reconstructionSuccessRate}%</span>
              </div>
            </div>

            {/* Quick action list */}
            <div className="space-y-3">
              <h3 className="text-sm font-bold text-gray-900 flex items-center gap-1 border-b pb-2">
                Urgent Action Required Tasks
              </h3>
              
              <div className="space-y-3 text-xs text-gray-700">
                {listings.filter(l => l.status === 'Pending').map(lst => (
                  <div key={lst.id} className="border border-gray-100 rounded-xl p-3 flex justify-between items-center bg-gray-50/50">
                    <div>
                      <p className="font-bold text-gray-950">{lst.title}</p>
                      <p className="text-[10px] text-gray-500">{lst.location.city} • Uploaded by {lst.ownerName}</p>
                    </div>

                    <button
                      onClick={() => setSelectedListingId(lst.id)}
                      className="bg-teal-600 hover:bg-teal-700 text-white text-[10px] font-bold px-3 py-1.5 rounded-lg shrink-0"
                    >
                      Audit Details
                    </button>
                  </div>
                ))}
              </div>
            </div>
          </div>
        )}

        {/* 2. LISTINGS INSPECT TAB */}
        {activeTab === 'listings' && (
          <div className="space-y-6">
            <h3 className="font-semibold text-gray-950 text-sm border-b pb-2">Pending Real Estate Listings Audit</h3>
            
            {selectedListingId && activeListingObj ? (
              <div className="bg-gray-50 p-5 rounded-2xl border space-y-4 text-xs leading-relaxed">
                <div className="flex justify-between items-center">
                  <h4 className="font-bold text-gray-900 uppercase">Reviewing Property Unit ID: {activeListingObj.id}</h4>
                  <button 
                    onClick={() => setSelectedListingId(null)}
                    className="p-1 text-gray-400 hover:text-gray-900"
                  >
                    Close
                  </button>
                </div>

                <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                  <div className="space-y-1.5">
                    <p>Title: <strong className="text-gray-900">{activeListingObj.title}</strong></p>
                    <p>Price: <strong className="text-teal-750 font-mono">{formatLKR(activeListingObj.priceLKR)}</strong></p>
                    <p>Owner: <strong>{activeListingObj.ownerName}</strong> ({activeListingObj.ownerEmail})</p>
                    <p>Address: <strong>{activeListingObj.location.exactAddress}</strong></p>
                  </div>

                  <div className="space-y-2">
                    <label className="font-bold text-gray-600 block">Administrative Internal Memo Notes</label>
                    <textarea
                      rows={2}
                      className="w-full text-xs p-2 border bg-white rounded focus:ring-1 focus:ring-teal-500"
                      value={adminMemo}
                      onChange={e => setAdminMemo(e.target.value)}
                    />
                  </div>
                </div>

                <div className="flex gap-2 justify-end pt-3 border-t">
                  <button
                    onClick={() => handleActionListing(activeListingObj.id, 'Approved')}
                    className="bg-emerald-600 hover:bg-emerald-700 text-white font-bold py-1.5 px-4 rounded-lg"
                  >
                    Approve & Publish Live
                  </button>
                  <button
                    onClick={() => handleActionListing(activeListingObj.id, 'Rejected')}
                    className="bg-rose-600 hover:bg-rose-700 text-white font-bold py-1.5 px-4 rounded-lg"
                  >
                    Reject Ad Content
                  </button>
                  <button
                    onClick={() => handleActionListing(activeListingObj.id, 'Pending')}
                    className="bg-amber-600 hover:bg-amber-700 text-white font-bold py-1.5 px-4 rounded-lg"
                  >
                    Request Modification drafts
                  </button>
                </div>
              </div>
            ) : listings.filter(l => l.status === 'Pending').length === 0 ? (
              <p className="text-gray-400 text-xs italic">All submitted listings are verified and approved! No items waiting in direct queue.</p>
            ) : (
              <div className="space-y-3">
                {listings.filter(l => l.status === 'Pending').map(lst => (
                  <div key={lst.id} className="border p-4 rounded-xl flex justify-between items-center flex-wrap gap-4">
                    <div className="text-xs space-y-1">
                      <p className="font-bold text-gray-900">{lst.title}</p>
                      <p className="text-gray-500">{lst.location.city} • LKR {lst.priceLKR.toLocaleString()}</p>
                      <p className="text-[10px] text-gray-400">Owner: {lst.ownerName} ({lst.ownerPhone})</p>
                    </div>

                    <button
                      onClick={() => setSelectedListingId(lst.id)}
                      className="bg-neutral-900 text-white hover:bg-neutral-800 text-[11px] font-bold px-4 py-2 rounded-xl"
                    >
                      Conduct Audit Check
                    </button>
                  </div>
                ))}
              </div>
            )}
          </div>
        )}

        {/* 3. OWNER VERIFICATION & DOCUMENT STAGES */}
        {activeTab === 'verification' && (
          <div className="space-y-6 text-xs">
            <h3 className="font-semibold text-gray-950 text-sm border-b pb-2">Identity & Sinnakkara Deed Audit Queue</h3>
            
            <div className="space-y-4">
              {listings.filter(l => !l.verifiedOwner && (l.documents.nicUploaded || l.documents.deedUploaded)).map(lst => (
                <div key={lst.id} className="border p-5 rounded-2xl space-y-3 bg-gray-55/40">
                  <div className="flex justify-between border-b pb-2 flex-wrap gap-2">
                    <div>
                      <p className="font-bold text-gray-900">{lst.ownerName}</p>
                      <p className="text-[10px] text-gray-450 font-mono">Property: {lst.title}</p>
                    </div>
                    <span className="text-[10px] text-yellow-800 font-bold bg-yellow-50 px-2 py-0.5 rounded">
                      Pending document verification review
                    </span>
                  </div>

                  <div className="grid grid-cols-2 sm:grid-cols-4 gap-3 text-[10px]">
                    <div className="p-2 border rounded bg-white text-center">
                      <span className="text-gray-500 block mb-1">NIC Card Check</span>
                      <strong className={lst.documents.nicUploaded ? 'text-teal-600' : 'text-gray-400'}>
                        {lst.documents.nicUploaded ? 'Uploaded (PNG Checked)' : 'Not supplied'}
                      </strong>
                    </div>

                    <div className="p-2 border rounded bg-white text-center">
                      <span className="text-gray-500 block mb-1">Property Deed Check</span>
                      <strong className={lst.documents.deedUploaded ? 'text-teal-600' : 'text-gray-400'}>
                        {lst.documents.deedUploaded ? 'Uploaded (Deed checked)' : 'Not supplied'}
                      </strong>
                    </div>

                    <div className="p-2 border rounded bg-white text-center">
                      <span className="text-gray-500 block mb-1">Survey Plan check</span>
                      <strong className={lst.documents.surveyPlanUploaded ? 'text-teal-600' : 'text-gray-400'}>
                        {lst.documents.surveyPlanUploaded ? 'Uploaded' : 'Not supplied'}
                      </strong>
                    </div>

                    <div className="p-2 border rounded bg-white text-center">
                      <span className="text-gray-500 block mb-1">Utility verify check</span>
                      <strong className={lst.documents.utilityBillUploaded ? 'text-teal-600' : 'text-gray-400'}>
                        {lst.documents.utilityBillUploaded ? 'Uploaded' : 'Not supplied'}
                      </strong>
                    </div>
                  </div>

                  <div className="flex gap-2 justify-end pt-2">
                    <button
                      onClick={() => {
                        onReviewListing(lst.id, 'Live');
                        alert('Simulated Admin: Owner documentation fully approved. Trust score is boosted, and property is marked Verified Live.');
                      }}
                      className="bg-teal-600 hover:bg-teal-700 text-white text-[11px] font-bold px-3 py-1.5 rounded-lg"
                    >
                      Verify Owner Status & Approve
                    </button>
                    <button
                      onClick={() => alert('Administrative report drafted. Listing author is requested to re-upload clear folio page coordinates.')}
                      className="text-gray-500 border hover:bg-gray-50 text-[11px] px-3 py-1.5 rounded-lg"
                    >
                      Reject Deed copy
                    </button>
                  </div>
                </div>
              ))}

              {listings.filter(l => !l.verifiedOwner && (l.documents.nicUploaded || l.documents.deedUploaded)).length === 0 && (
                <p className="text-gray-400 italic">No landowners have documents currently waiting in review queue.</p>
              )}
            </div>
          </div>
        )}

        {/* 4. AI RECONSTRUCTION JOBS TAB */}
        {activeTab === 'tours' && (
          <div className="space-y-6 text-xs">
            <h3 className="font-semibold text-gray-950 text-sm border-b pb-2">AI 3D walkthrough compilations terminal</h3>

            <div className="space-y-4">
              {tourJobs.map(job => (
                <div key={job.id} className="border p-4 rounded-xl flex items-center justify-between flex-wrap gap-4">
                  <div className="space-y-1">
                    <span className="text-[9px] font-mono font-bold text-gray-400">Job ref: {job.id}</span>
                    <p className="font-bold text-gray-900 leading-snug">{job.propertyTitle}</p>
                    <p className="text-gray-500">
                      Provider: <strong className="font-mono text-indigo-700">{job.provider}</strong> • Video check score: <strong>{job.videoQualityScore ? `${job.videoQualityScore}/100` : 'None'}</strong>
                    </p>
                    {job.errorMessage && (
                      <p className="text-[10px] text-rose-700 bg-rose-50 p-2 rounded max-w-xl">
                        Fail trigger: <em>"{job.errorMessage}"</em>
                      </p>
                    )}
                  </div>

                  <div className="text-right space-y-2">
                    <span className="font-bold block text-[10px] uppercase font-sans text-teal-800">
                      {job.status} ({job.progressPercentage}%)
                    </span>

                    <div className="flex gap-2">
                      {job.status === 'Failed' ? (
                        <button
                          onClick={() => onRetryTourJob(job.id)}
                          className="bg-indigo-650 hover:bg-indigo-700 text-white font-bold text-[10px] px-2.5 py-1 rounded"
                        >
                          Retry Reconstruction
                        </button>
                      ) : (
                        <button
                          onClick={() => onCancelTourJob(job.id)}
                          className="bg-rose-600 hover:bg-rose-700 text-white font-semibold text-[10px] px-2.5 py-1 rounded"
                        >
                          Cancel Render
                        </button>
                      )}
                    </div>
                  </div>
                </div>
              ))}
            </div>
          </div>
        )}

        {/* 5. PAYMENTS LEDGER TAB */}
        {activeTab === 'payments' && (
          <div className="space-y-6 text-xs">
            <h3 className="font-semibold text-gray-950 text-sm border-b pb-2">Billing Ledger Index</h3>

            <div className="space-y-3">
              {payments.map(pay => (
                <div key={pay.id} className="border p-4 rounded-xl flex justify-between items-center bg-gray-50/50">
                  <div className="space-y-1">
                    <span className="text-[9px] font-mono text-gray-400">Trans Ref: {pay.id} • {pay.date}</span>
                    <p className="font-bold text-gray-950">{pay.purpose}</p>
                    <p className="text-gray-500">Owner: {pay.ownerName} • Gateway: {pay.provider} sandbox LKR channel</p>
                  </div>

                  <div className="text-right space-y-2">
                    <p className="font-bold text-teal-700 text-sm font-mono">{formatLKR(pay.amountLKR)}</p>
                    <div className="flex gap-1.5 justify-end">
                      {pay.status === 'Refunded' ? (
                        <span className="text-[10px] bg-red-100 text-red-800 px-2.5 py-1.5 rounded-xl font-bold">
                          Refunded LKR
                        </span>
                      ) : (
                        <>
                          <button
                            onClick={() => onRefundPayment(pay.id)}
                            className="bg-rose-600 hover:bg-rose-700 text-white text-[10px] font-medium px-2 py-1 rounded transition-colors"
                          >
                            Refund Transaction
                          </button>
                          <button
                            onClick={() => handleSimulateCredit(pay.ownerId, pay.amountLKR)}
                            className="bg-teal-605 text-teal-900 text-[10px] hover:bg-teal-100 px-2 py-1.5 rounded-lg font-bold"
                          >
                            Credit Account
                          </button>
                        </>
                      )}
                    </div>
                  </div>
                </div>
              ))}
            </div>
          </div>
        )}

        {/* 6. SECURITY AUDIT TRAIL TAB */}
        {activeTab === 'audit' && (
          <div className="space-y-4 text-xs">
            <h3 className="font-semibold text-gray-950 text-sm border-b pb-2">Security Audit logs</h3>
            
            <div className="bg-neutral-950 text-emerald-400 p-4 rounded-xl font-mono text-[10px] space-y-2 leading-relaxed">
              {auditLogs.map(log => (
                <div key={log.id} className="border-b border-neutral-900 pb-2">
                  <div className="flex justify-between text-[9px] text-gray-500">
                    <span>{log.date}</span>
                    <span>Admin User: {log.user} (IP: {log.ip})</span>
                  </div>
                  <p className="text-emerald-300 mt-1">&gt;&gt; {log.event}</p>
                </div>
              ))}
            </div>
          </div>
        )}
      </main>
    </div>
  );
};
