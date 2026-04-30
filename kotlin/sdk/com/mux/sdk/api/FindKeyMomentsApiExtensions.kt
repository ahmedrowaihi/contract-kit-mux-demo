package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** POST /robots/v0/jobs/find-key-moments */
public suspend fun FindKeyMomentsApi.createFindKeyMomentsJob(
    body: CreateFindKeyMomentsJobRequest
): FindKeyMomentsJobResponse {
    return this.createFindKeyMomentsJob(body = body, options = RequestOptions())
}

/** POST /robots/v0/jobs/find-key-moments */
public suspend fun FindKeyMomentsApi.createFindKeyMomentsJobWithResponse(
    body: CreateFindKeyMomentsJobRequest
): Pair<FindKeyMomentsJobResponse, Response> {
    return this.createFindKeyMomentsJobWithResponse(body = body, options = RequestOptions())
}

/** GET /robots/v0/jobs/find-key-moments/{JOB_ID} */
public suspend fun FindKeyMomentsApi.getFindKeyMomentsJob(
    JOBID: String
): FindKeyMomentsJobResponse {
    return this.getFindKeyMomentsJob(JOBID = JOBID, options = RequestOptions())
}

/** GET /robots/v0/jobs/find-key-moments/{JOB_ID} */
public suspend fun FindKeyMomentsApi.getFindKeyMomentsJobWithResponse(
    JOBID: String
): Pair<FindKeyMomentsJobResponse, Response> {
    return this.getFindKeyMomentsJobWithResponse(JOBID = JOBID, options = RequestOptions())
}
