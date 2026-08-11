package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface FindBestThumbnailsApi {
    /** POST /robots/v0/jobs/find-best-thumbnails */
    suspend fun createFindBestThumbnailsJob(
        body: CreateFindBestThumbnailsJobRequest,
        options: RequestOptions
    ): FindBestThumbnailsJobResponse

    /** POST /robots/v0/jobs/find-best-thumbnails */
    suspend fun createFindBestThumbnailsJobWithResponse(
        body: CreateFindBestThumbnailsJobRequest,
        options: RequestOptions
    ): Pair<FindBestThumbnailsJobResponse, Response>

    /** GET /robots/v0/jobs/find-best-thumbnails/{JOB_ID} */
    suspend fun getFindBestThumbnailsJob(
        JOBID: String,
        options: RequestOptions
    ): FindBestThumbnailsJobResponse

    /** GET /robots/v0/jobs/find-best-thumbnails/{JOB_ID} */
    suspend fun getFindBestThumbnailsJobWithResponse(
        JOBID: String,
        options: RequestOptions
    ): Pair<FindBestThumbnailsJobResponse, Response>
}
