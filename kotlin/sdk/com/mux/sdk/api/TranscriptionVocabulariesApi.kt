package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface TranscriptionVocabulariesApi {
    /** GET /video/v1/transcription-vocabularies */
    suspend fun listTranscriptionVocabularies(
        limit: Int?,
        page: Int?,
        options: RequestOptions
    ): ListTranscriptionVocabulariesResponse

    /** GET /video/v1/transcription-vocabularies */
    suspend fun listTranscriptionVocabulariesWithResponse(
        limit: Int?,
        page: Int?,
        options: RequestOptions
    ): Pair<ListTranscriptionVocabulariesResponse, Response>

    /** POST /video/v1/transcription-vocabularies */
    suspend fun createTranscriptionVocabulary(
        body: CreateTranscriptionVocabularyRequest,
        options: RequestOptions
    ): TranscriptionVocabularyResponse

    /** POST /video/v1/transcription-vocabularies */
    suspend fun createTranscriptionVocabularyWithResponse(
        body: CreateTranscriptionVocabularyRequest,
        options: RequestOptions
    ): Pair<TranscriptionVocabularyResponse, Response>

    /** GET /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID} */
    suspend fun getTranscriptionVocabulary(
        TRANSCRIPTIONVOCABULARYID: String,
        options: RequestOptions
    ): TranscriptionVocabularyResponse

    /** GET /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID} */
    suspend fun getTranscriptionVocabularyWithResponse(
        TRANSCRIPTIONVOCABULARYID: String,
        options: RequestOptions
    ): Pair<TranscriptionVocabularyResponse, Response>

    /** PUT /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID} */
    suspend fun updateTranscriptionVocabulary(
        TRANSCRIPTIONVOCABULARYID: String,
        body: UpdateTranscriptionVocabularyRequest,
        options: RequestOptions
    ): TranscriptionVocabularyResponse

    /** PUT /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID} */
    suspend fun updateTranscriptionVocabularyWithResponse(
        TRANSCRIPTIONVOCABULARYID: String,
        body: UpdateTranscriptionVocabularyRequest,
        options: RequestOptions
    ): Pair<TranscriptionVocabularyResponse, Response>

    /** DELETE /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID} */
    suspend fun deleteTranscriptionVocabulary(
        TRANSCRIPTIONVOCABULARYID: String,
        options: RequestOptions
    )

    /** DELETE /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID} */
    suspend fun deleteTranscriptionVocabularyWithResponse(
        TRANSCRIPTIONVOCABULARYID: String,
        options: RequestOptions
    ): Response
}
