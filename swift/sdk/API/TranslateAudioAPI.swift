import Foundation

public protocol TranslateAudioAPI {
    /// POST /robots/v0/jobs/translate-audio
    func createTranslateAudioJob(
        body: CreateTranslateAudioJobRequest,
        options: RequestOptions
    ) async throws -> TranslateAudioJobResponse

    /// POST /robots/v0/jobs/translate-audio
    func createTranslateAudioJobWithResponse(
        body: CreateTranslateAudioJobRequest,
        options: RequestOptions
    ) async throws -> (TranslateAudioJobResponse, HTTPURLResponse)

    /// GET /robots/v0/jobs/translate-audio/{JOB_ID}
    func getTranslateAudioJob(
        JOBID: String,
        options: RequestOptions
    ) async throws -> TranslateAudioJobResponse

    /// GET /robots/v0/jobs/translate-audio/{JOB_ID}
    func getTranslateAudioJobWithResponse(
        JOBID: String,
        options: RequestOptions
    ) async throws -> (TranslateAudioJobResponse, HTTPURLResponse)
}
