package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface GeneratePremiumCaptionsApi {
    /** POST /robots/v0/jobs/generate-premium-captions */
    suspend fun createGeneratePremiumCaptionsJob(
        body: CreateGeneratePremiumCaptionsJobRequest,
        options: RequestOptions
    ): GeneratePremiumCaptionsJobResponse

    /** POST /robots/v0/jobs/generate-premium-captions */
    suspend fun createGeneratePremiumCaptionsJobWithResponse(
        body: CreateGeneratePremiumCaptionsJobRequest,
        options: RequestOptions
    ): Pair<GeneratePremiumCaptionsJobResponse, Response>

    /** GET /robots/v0/jobs/generate-premium-captions/{JOB_ID} */
    suspend fun getGeneratePremiumCaptionsJob(
        JOBID: String,
        options: RequestOptions
    ): GeneratePremiumCaptionsJobResponse

    /** GET /robots/v0/jobs/generate-premium-captions/{JOB_ID} */
    suspend fun getGeneratePremiumCaptionsJobWithResponse(
        JOBID: String,
        options: RequestOptions
    ): Pair<GeneratePremiumCaptionsJobResponse, Response>
}
