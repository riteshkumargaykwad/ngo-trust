export const DOC_TYPES = [
  { value: 'registration_certificate', label: 'Registration certificate' },
  { value: 'pan_card', label: 'PAN card' },
  { value: '80g_certificate', label: '80G certificate' },
  { value: 'address_proof', label: 'Address proof' },
  { value: 'other', label: 'Other' },
]

export function docTypeLabel(value) {
  return DOC_TYPES.find((d) => d.value === value)?.label ?? value
}

/** Normalizes an API NGO. Private fields are empty strings when the API did not send them. */
export function toNgo(raw) {
  return {
    id: String(raw.id),
    name: String(raw.name),
    description: raw.description ?? '',
    city: raw.city ?? '',
    state: raw.state ?? '',
    website: raw.website ?? '',
    status: String(raw.status),
    verified: Boolean(raw.verified),
    verifiedAt: raw.verified_at ?? null,
    registrationNo: raw.registration_no ?? '',
    tax80gNo: raw.tax_80g_no ?? '',
    address: raw.address ?? '',
    reviewNote: raw.review_note ?? '',
    createdAt: raw.created_at ?? null,
    owner: raw.owner ? { name: raw.owner.name, email: raw.owner.email } : null,
    documents: (raw.documents ?? []).map(toDocument),
  }
}

export function toDocument(raw) {
  return {
    id: String(raw.id),
    docType: raw.doc_type,
    fileName: raw.file_name,
    mime: raw.mime,
    sizeBytes: raw.size_bytes,
    sha256: raw.sha256,
    uploadedAt: raw.uploaded_at,
    downloadUrl: raw.download_url,
  }
}
