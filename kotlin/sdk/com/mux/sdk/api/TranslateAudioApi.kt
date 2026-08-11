package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface TranslateAudioApi {
    /** POST /robots/v0/jobs/translate-audio */
    suspend fun createTranslateAudioJob(
        body: CreateTranslateAudioJobRequest,
        options: RequestOptions
    ): TranslateAudioJobResponse

    /** POST /robots/v0/jobs/translate-audio */
    suspend fun createTranslateAudioJobWithResponse(
        body: CreateTranslateAudioJobRequest,
        options: RequestOptions
    ): Pair<TranslateAudioJobResponse, Response>

    /** GET /robots/v0/jobs/translate-audio/{JOB_ID} */
    suspend fun getTranslateAudioJob(
        JOBID: String,
        options: RequestOptions
    ): TranslateAudioJobResponse

    /** GET /robots/v0/jobs/translate-audio/{JOB_ID} */
    suspend fun getTranslateAudioJobWithResponse(
        JOBID: String,
        options: RequestOptions
    ): Pair<TranslateAudioJobResponse, Response>
}
