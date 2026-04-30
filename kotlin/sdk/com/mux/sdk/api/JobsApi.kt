package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface JobsApi {
    /** GET /robots/v0/jobs */
    suspend fun listJobs(
        workflow: ListJobs_Param_Workflow?,
        status: Any?,
        assetId: String?,
        limit: Int?,
        page: Int?,
        options: RequestOptions
    ): ListJobsResponse

    /** GET /robots/v0/jobs */
    suspend fun listJobsWithResponse(
        workflow: ListJobs_Param_Workflow?,
        status: Any?,
        assetId: String?,
        limit: Int?,
        page: Int?,
        options: RequestOptions
    ): Pair<ListJobsResponse, Response>

    /** POST /robots/v0/jobs/{JOB_ID}/cancel */
    suspend fun cancelJob(
        JOBID: String,
        options: RequestOptions
    ): CancelJobResponse

    /** POST /robots/v0/jobs/{JOB_ID}/cancel */
    suspend fun cancelJobWithResponse(
        JOBID: String,
        options: RequestOptions
    ): Pair<CancelJobResponse, Response>
}
