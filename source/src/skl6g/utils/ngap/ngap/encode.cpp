#include "encode.h"
#include <memory>
#include <string.h>

bool Encode(const asn_TYPE_descriptor_t desc, void* pdu, uint8_t* buffer) {
	asn_encode_to_new_buffer_result_t res = asn_encode_to_new_buffer(0, ATS_ALIGNED_CANONICAL_PER, &desc, pdu);
	// UERAMSIM 用的是ATS_ALIGNED_CANONICAL_PER，标准上说是ATS_ALIGNED_BASIC_PER
	
	ssize_t encoded = res.result.encoded;

	if (res.buffer && encoded > 0) {
		//buffer = new uint8_t[encoded];
		buffer = (uint8_t*)calloc(encoded, sizeof(uint8_t));
		memcpy(buffer, res.buffer, encoded);
		free(res.buffer);
		return true; 
	}
	else {
		fprintf(stderr, "Failed to encode % s, estimated % zd bytes\n",desc.name, res.result.encoded);
		return false;
	}
}
