package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface FindKeyMomentsApi {
    /** POST /robots/v0/jobs/find-key-moments */
    suspend fun createFindKeyMomentsJob(
        body: CreateFindKeyMomentsJobRequest,
        options: RequestOptions
    ): FindKeyMomentsJobResponse

    /** POST /robots/v0/jobs/find-key-moments */
    suspend fun createFindKeyMomentsJobWithResponse(
        body: CreateFindKeyMomentsJobRequest,
        options: RequestOptions
    ): Pair<FindKeyMomentsJobResponse, Response>

    /** GET /robots/v0/jobs/find-key-moments/{JOB_ID} */
    suspend fun getFindKeyMomentsJob(
        JOBID: String,
        options: RequestOptions
    ): FindKeyMomentsJobResponse

    /** GET /robots/v0/jobs/find-key-moments/{JOB_ID} */
    suspend fun getFindKeyMomentsJobWithResponse(
        JOBID: String,
        options: RequestOptions
    ): Pair<FindKeyMomentsJobResponse, Response>
}
