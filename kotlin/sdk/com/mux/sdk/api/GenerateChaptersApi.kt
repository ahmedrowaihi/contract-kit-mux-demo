package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface GenerateChaptersApi {
    /** POST /robots/v0/jobs/generate-chapters */
    suspend fun createGenerateChaptersJob(
        body: CreateGenerateChaptersJobRequest,
        options: RequestOptions
    ): GenerateChaptersJobResponse

    /** POST /robots/v0/jobs/generate-chapters */
    suspend fun createGenerateChaptersJobWithResponse(
        body: CreateGenerateChaptersJobRequest,
        options: RequestOptions
    ): Pair<GenerateChaptersJobResponse, Response>

    /** GET /robots/v0/jobs/generate-chapters/{JOB_ID} */
    suspend fun getGenerateChaptersJob(
        JOBID: String,
        options: RequestOptions
    ): GenerateChaptersJobResponse

    /** GET /robots/v0/jobs/generate-chapters/{JOB_ID} */
    suspend fun getGenerateChaptersJobWithResponse(
        JOBID: String,
        options: RequestOptions
    ): Pair<GenerateChaptersJobResponse, Response>
}
