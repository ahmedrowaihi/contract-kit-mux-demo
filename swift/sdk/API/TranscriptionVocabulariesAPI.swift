import Foundation

public protocol TranscriptionVocabulariesAPI {
    /// GET /video/v1/transcription-vocabularies
    func listTranscriptionVocabularies(
        limit: Int32?,
        page: Int32?,
        options: RequestOptions
    ) async throws -> ListTranscriptionVocabulariesResponse

    /// GET /video/v1/transcription-vocabularies
    func listTranscriptionVocabulariesWithResponse(
        limit: Int32?,
        page: Int32?,
        options: RequestOptions
    ) async throws -> (ListTranscriptionVocabulariesResponse, HTTPURLResponse)

    /// POST /video/v1/transcription-vocabularies
    func createTranscriptionVocabulary(
        body: CreateTranscriptionVocabularyRequest,
        options: RequestOptions
    ) async throws -> TranscriptionVocabularyResponse

    /// POST /video/v1/transcription-vocabularies
    func createTranscriptionVocabularyWithResponse(
        body: CreateTranscriptionVocabularyRequest,
        options: RequestOptions
    ) async throws -> (TranscriptionVocabularyResponse, HTTPURLResponse)

    /// GET /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID}
    func getTranscriptionVocabulary(
        TRANSCRIPTIONVOCABULARYID: String,
        options: RequestOptions
    ) async throws -> TranscriptionVocabularyResponse

    /// GET /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID}
    func getTranscriptionVocabularyWithResponse(
        TRANSCRIPTIONVOCABULARYID: String,
        options: RequestOptions
    ) async throws -> (TranscriptionVocabularyResponse, HTTPURLResponse)

    /// PUT /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID}
    func updateTranscriptionVocabulary(
        TRANSCRIPTIONVOCABULARYID: String,
        body: UpdateTranscriptionVocabularyRequest,
        options: RequestOptions
    ) async throws -> TranscriptionVocabularyResponse

    /// PUT /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID}
    func updateTranscriptionVocabularyWithResponse(
        TRANSCRIPTIONVOCABULARYID: String,
        body: UpdateTranscriptionVocabularyRequest,
        options: RequestOptions
    ) async throws -> (TranscriptionVocabularyResponse, HTTPURLResponse)

    /// DELETE /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID}
    func deleteTranscriptionVocabulary(
        TRANSCRIPTIONVOCABULARYID: String,
        options: RequestOptions
    ) async throws

    /// DELETE /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID}
    func deleteTranscriptionVocabularyWithResponse(
        TRANSCRIPTIONVOCABULARYID: String,
        options: RequestOptions
    ) async throws -> HTTPURLResponse
}
