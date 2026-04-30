package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface SummarizeApi {
    /** POST /robots/v0/jobs/summarize */
    suspend fun createSummarizeJob(
        body: CreateSummarizeJobRequest,
        options: RequestOptions
    ): SummarizeJobResponse

    /** POST /robots/v0/jobs/summarize */
    suspend fun createSummarizeJobWithResponse(
        body: CreateSummarizeJobRequest,
        options: RequestOptions
    ): Pair<SummarizeJobResponse, Response>

    /** GET /robots/v0/jobs/summarize/{JOB_ID} */
    suspend fun getSummarizeJob(
        JOBID: String,
        options: RequestOptions
    ): SummarizeJobResponse

    /** GET /robots/v0/jobs/summarize/{JOB_ID} */
    suspend fun getSummarizeJobWithResponse(
        JOBID: String,
        options: RequestOptions
    ): Pair<SummarizeJobResponse, Response>
}
