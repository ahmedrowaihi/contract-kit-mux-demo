package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface ModerateApi {
    /** POST /robots/v0/jobs/moderate */
    suspend fun createModerateJob(
        body: CreateModerateJobRequest,
        options: RequestOptions
    ): ModerateJobResponse

    /** POST /robots/v0/jobs/moderate */
    suspend fun createModerateJobWithResponse(
        body: CreateModerateJobRequest,
        options: RequestOptions
    ): Pair<ModerateJobResponse, Response>

    /** GET /robots/v0/jobs/moderate/{JOB_ID} */
    suspend fun getModerateJob(
        JOBID: String,
        options: RequestOptions
    ): ModerateJobResponse

    /** GET /robots/v0/jobs/moderate/{JOB_ID} */
    suspend fun getModerateJobWithResponse(
        JOBID: String,
        options: RequestOptions
    ): Pair<ModerateJobResponse, Response>
}
