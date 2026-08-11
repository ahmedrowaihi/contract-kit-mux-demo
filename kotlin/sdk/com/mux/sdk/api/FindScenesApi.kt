package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface FindScenesApi {
    /** POST /robots/v0/jobs/find-scenes */
    suspend fun createFindScenesJob(
        body: CreateFindScenesJobRequest,
        options: RequestOptions
    ): FindScenesJobResponse

    /** POST /robots/v0/jobs/find-scenes */
    suspend fun createFindScenesJobWithResponse(
        body: CreateFindScenesJobRequest,
        options: RequestOptions
    ): Pair<FindScenesJobResponse, Response>

    /** GET /robots/v0/jobs/find-scenes/{JOB_ID} */
    suspend fun getFindScenesJob(
        JOBID: String,
        options: RequestOptions
    ): FindScenesJobResponse

    /** GET /robots/v0/jobs/find-scenes/{JOB_ID} */
    suspend fun getFindScenesJobWithResponse(
        JOBID: String,
        options: RequestOptions
    ): Pair<FindScenesJobResponse, Response>
}
