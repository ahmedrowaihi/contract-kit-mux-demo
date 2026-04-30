package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface TranslateCaptionsApi {
    /** POST /robots/v0/jobs/translate-captions */
    suspend fun createTranslateCaptionsJob(
        body: CreateTranslateCaptionsJobRequest,
        options: RequestOptions
    ): TranslateCaptionsJobResponse

    /** POST /robots/v0/jobs/translate-captions */
    suspend fun createTranslateCaptionsJobWithResponse(
        body: CreateTranslateCaptionsJobRequest,
        options: RequestOptions
    ): Pair<TranslateCaptionsJobResponse, Response>

    /** GET /robots/v0/jobs/translate-captions/{JOB_ID} */
    suspend fun getTranslateCaptionsJob(
        JOBID: String,
        options: RequestOptions
    ): TranslateCaptionsJobResponse

    /** GET /robots/v0/jobs/translate-captions/{JOB_ID} */
    suspend fun getTranslateCaptionsJobWithResponse(
        JOBID: String,
        options: RequestOptions
    ): Pair<TranslateCaptionsJobResponse, Response>
}
