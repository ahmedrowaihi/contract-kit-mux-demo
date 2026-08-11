package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** POST /robots/v0/jobs/generate-premium-captions */
public suspend fun GeneratePremiumCaptionsApi.createGeneratePremiumCaptionsJob(
    body: CreateGeneratePremiumCaptionsJobRequest
): GeneratePremiumCaptionsJobResponse {
    return this.createGeneratePremiumCaptionsJob(body = body, options = RequestOptions())
}

/** POST /robots/v0/jobs/generate-premium-captions */
public suspend fun GeneratePremiumCaptionsApi.createGeneratePremiumCaptionsJobWithResponse(
    body: CreateGeneratePremiumCaptionsJobRequest
): Pair<GeneratePremiumCaptionsJobResponse, Response> {
    return this.createGeneratePremiumCaptionsJobWithResponse(body = body, options = RequestOptions())
}

/** GET /robots/v0/jobs/generate-premium-captions/{JOB_ID} */
public suspend fun GeneratePremiumCaptionsApi.getGeneratePremiumCaptionsJob(
    JOBID: String
): GeneratePremiumCaptionsJobResponse {
    return this.getGeneratePremiumCaptionsJob(JOBID = JOBID, options = RequestOptions())
}

/** GET /robots/v0/jobs/generate-premium-captions/{JOB_ID} */
public suspend fun GeneratePremiumCaptionsApi.getGeneratePremiumCaptionsJobWithResponse(
    JOBID: String
): Pair<GeneratePremiumCaptionsJobResponse, Response> {
    return this.getGeneratePremiumCaptionsJobWithResponse(JOBID = JOBID, options = RequestOptions())
}
