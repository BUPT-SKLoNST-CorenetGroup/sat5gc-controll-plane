#include <asn_application.h>
#include <asn_codecs.h>
#include <per_decoder.h>
#include <NGAP-PDU.h>

NGAP_PDU * decode(const asn_TYPE_descriptor_t *desc, const uint8_t* buffer, size_t size) {
    NGAP_PDU * pdu = (NGAP_PDU*)calloc(1, sizeof(NGAP_PDU));
    asn_dec_rval_t * result = aper_decode(NULL, desc, (void**)&pdu, buffer, size, 0,0);
    if(result->code != RC_OK) {
        ASN_STRUCT_FREE(*desc, pdu);
        return NULL;
    }
    return pdu;
}
