//! Native, explicit consent flow. Opening or dismissing it never accepts terms.
use crate::i18n::Locale;
use crate::ipc::{self, TermsReview};
use crate::theme::font_semibold;
use crate::{App, Message, card_style};
use iced::widget::{
    button, checkbox, column, container, mouse_area, row, scrollable, space, stack, text,
};
use iced::{Background, Color, Element, Fill, Length, Task};

#[derive(Default)]
pub(crate) struct TermsUiState {
    pub open: bool,
    pub loading: bool,
    pub submitting: bool,
    pub confirmed: bool,
    pub review: Option<TermsReview>,
    pub error: Option<String>,
}

fn label(locale: Locale, en: &'static str, zh: &'static str, ko: &'static str) -> &'static str {
    match locale {
        Locale::ZhCn => zh,
        Locale::En => en,
        Locale::Ko => ko,
    }
}

impl App {
    pub(crate) fn relocalize_terms_error(&mut self) {
        if let Some(error) = &self.error_banner
            && ipc::is_terms_required(error)
        {
            self.error_banner = Some(ipc::service_error_message(error, self.locale));
        }
    }

    pub(crate) fn require_terms_review(&mut self) -> Task<Message> {
        if self.terms.open {
            Task::none()
        } else {
            self.update_terms(Message::OpenTerms)
        }
    }

    pub(crate) fn update_terms(&mut self, message: Message) -> Task<Message> {
        match message {
            Message::OpenTerms => {
                self.terms.open = true;
                self.settings_modal_open = false;
                self.search_modal_open = false;
                if self.terms.loading || self.terms.submitting {
                    return Task::none();
                }
                self.terms.loading = true;
                self.terms.confirmed = false;
                self.terms.review = None;
                self.terms.error = None;
                Task::perform(ipc::get_terms(), Message::TermsReviewed)
            }
            Message::CloseTerms => {
                if !self.terms.submitting {
                    self.terms.open = false;
                    self.terms.confirmed = false;
                }
                Task::none()
            }
            Message::TermsReviewed(result) => {
                self.terms.loading = false;
                self.terms.confirmed = false;
                match result {
                    Ok(review) => {
                        self.terms.review = Some(review);
                        self.terms.error = None;
                    }
                    Err(error) => {
                        self.terms.review = None;
                        self.terms.error = Some(error);
                    }
                }
                Task::none()
            }
            Message::ConfirmTerms(confirmed) => {
                if !self.terms.submitting && !self.terms.loading && self.terms.review.is_some() {
                    self.terms.confirmed = confirmed;
                }
                Task::none()
            }
            Message::AcceptTerms => {
                if !self.terms.open
                    || !self.terms.confirmed
                    || self.terms.submitting
                    || self.terms.loading
                {
                    return Task::none();
                }
                let Some(review) = self.terms.review.clone() else {
                    return Task::none();
                };
                self.terms.submitting = true;
                self.terms.error = None;
                Task::perform(ipc::accept_terms(review), Message::TermsAccepted)
            }
            Message::TermsAccepted(Ok(())) => {
                self.terms = TermsUiState::default();
                self.show_toast(label(
                    self.locale,
                    "Terms submitted. Syncing with Google…",
                    "条款确认已提交，正在重新同步…",
                    "약관 동의를 제출했습니다. 다시 동기화 중…",
                ));
                self.update_inner(Message::RefreshAll)
            }
            Message::TermsAccepted(Err(error)) => {
                self.terms.submitting = false;
                self.terms.confirmed = false;
                self.terms.review = None;
                self.terms.error = Some(error);
                Task::none()
            }
            _ => Task::none(),
        }
    }

    pub(crate) fn view_terms_modal(&self) -> Element<'_, Message> {
        let loc = self.locale;
        let pal = &self.palette;
        let tr = |en, zh, ko| label(loc, en, zh, ko);
        let mut body = column![
            text(tr("Review Google's terms", "确认 Google 服务条款", "Google 서비스 약관 검토"))
                .size(23).font(font_semibold()).color(pal.text_strong),
            text(tr(
                "Google requires consent before this account can chat. Read the official documents, then decide whether to agree.",
                "Google 要求此账号确认服务条款后才能聊天。请阅读官方文件，再决定是否同意。",
                "이 계정으로 채팅하려면 Google 약관 동의가 필요합니다. 공식 문서를 읽고 동의 여부를 결정하세요.",
            )).size(14).color(pal.text_secondary),
        ].spacing(14);

        if self.terms.loading {
            body = body.push(
                text(tr(
                    "Loading the current terms…",
                    "正在读取当前条款版本…",
                    "현재 약관을 불러오는 중…",
                ))
                .size(14),
            );
        }
        if let Some(review) = &self.terms.review {
            let terms = &review.terms;
            body = body.push(
                text(format!(
                    "{} {} · {}",
                    tr("Server version", "服务端版本", "서버 버전"),
                    terms.version_number,
                    terms.language
                ))
                .size(12)
                .color(pal.text_muted),
            );
            let mut content = column![].spacing(10);
            let mut has_content = false;
            for paragraph in [&terms.title, &terms.intro, &terms.short_text] {
                if !paragraph.trim().is_empty() {
                    content = content.push(text(paragraph.trim()).size(14).color(pal.text_primary));
                    has_content = true;
                }
            }
            for section in &terms.sections {
                if !section.heading.trim().is_empty() {
                    content = content.push(
                        text(&section.heading)
                            .size(16)
                            .font(font_semibold())
                            .color(pal.text_strong),
                    );
                    has_content = true;
                }
                for paragraph in &section.paragraphs {
                    if !paragraph.trim().is_empty() {
                        content = content.push(text(paragraph).size(14).color(pal.text_primary));
                        has_content = true;
                    }
                }
            }
            if !has_content {
                content = content.push(text(tr(
                    "Google returned a version without the full text. Please read the official pages below before confirming.",
                    "Google 此次仅返回条款版本。请打开下方官方页面阅读，再勾选确认。",
                    "Google이 약관 버전만 반환했습니다. 아래 공식 페이지를 읽은 후 확인하세요.",
                )).size(14).color(pal.text_secondary));
            }
            body = body.push(
                container(scrollable(content).height(Length::Fixed(if has_content {
                    185.0
                } else {
                    65.0
                })))
                .padding(14)
                .width(Fill)
                .style(move |_| card_style(pal.bg_chip, pal.border_subtle)),
            );

            let language = if loc.is_zh() {
                "zh-CN"
            } else if loc.is_en() {
                "en"
            } else {
                "ko"
            };
            let privacy = if terms.privacy_url.trim().is_empty() {
                format!("https://support.google.com/gemini/answer/13594961?hl={language}")
            } else {
                format!(
                    "{}{}hl={language}",
                    terms.privacy_url,
                    if terms.privacy_url.contains('?') {
                        "&"
                    } else {
                        "?"
                    }
                )
            };
            body = body.push(
                row![
                    button(
                        text(tr(
                            "Google Terms of Service ↗",
                            "Google 服务条款 ↗",
                            "Google 서비스 약관 ↗"
                        ))
                        .size(13)
                    )
                    .on_press(Message::OpenExternalUrl(format!(
                        "https://policies.google.com/terms?hl={language}"
                    )))
                    .padding([8, 10]),
                    button(
                        text(tr(
                            "Gemini privacy notice ↗",
                            "Gemini 隐私说明 ↗",
                            "Gemini 개인정보 안내 ↗"
                        ))
                        .size(13)
                    )
                    .on_press(Message::OpenExternalUrl(privacy))
                    .padding([8, 10]),
                ]
                .spacing(10),
            );
            body = body.push(
                button(
                    text(tr(
                        "Generative AI Prohibited Use Policy ↗",
                        "生成式 AI 使用限制政策 ↗",
                        "생성형 AI 사용 금지 정책 ↗",
                    ))
                    .size(13),
                )
                .on_press(Message::OpenExternalUrl(format!(
                    "https://policies.google.com/terms/generative-ai/use-policy?hl={language}"
                )))
                .padding([8, 10]),
            );

            body = body.push(text(tr(
                "This confirms the main Gemini terms only. Personal results, Live, MCP and remote computer access are not enabled by this action.",
                "此次仅确认 Gemini 基本服务条款，不会同时开启个人结果、Live、MCP 或远程电脑控制。",
                "Gemini 기본 약관만 확인합니다. 개인 검색결과, Live, MCP, 원격 컴퓨터 제어는 활성화하지 않습니다.",
            )).size(12).color(pal.text_muted));
            body = body.push(checkbox(self.terms.confirmed)
                .label(tr(
                    "I have read and agree to the terms above and have reviewed the privacy notice.",
                    "我已阅读并同意上述条款，已查看隐私说明。",
                    "위 약관을 읽고 동의하며 개인정보 안내를 확인했습니다.",
                ))
                .on_toggle_maybe((!self.terms.submitting).then_some(Message::ConfirmTerms))
                .text_size(14));
        }
        if let Some(error) = &self.terms.error {
            body = body.push(text(error).size(13).color(pal.danger));
            body = body.push(
                text(tr(
                    "Load the current version again before retrying.",
                    "请重新读取当前版本后重试。",
                    "현재 버전을 다시 불러온 후 재시도하세요.",
                ))
                .size(12)
                .color(pal.text_secondary),
            );
        }
        let mut footer = row![space::horizontal()].spacing(12);
        footer = footer.push(
            button(text(tr("Not now", "暂不同意", "나중에")).size(14))
                .on_press_maybe((!self.terms.submitting).then_some(Message::CloseTerms))
                .padding([9, 16]),
        );
        if self.terms.review.is_none() && !self.terms.loading {
            footer = footer.push(
                button(text(tr("Reload terms", "重新读取", "다시 불러오기")).size(14))
                    .on_press(Message::OpenTerms)
                    .padding([9, 16]),
            );
        }
        footer = footer.push(
            button(
                text(if self.terms.submitting {
                    tr("Submitting…", "正在提交…", "제출 중…")
                } else {
                    tr("Agree and continue", "同意并继续", "동의하고 계속")
                })
                .size(14),
            )
            .on_press_maybe(
                (self.terms.confirmed
                    && self.terms.review.is_some()
                    && !self.terms.submitting
                    && !self.terms.loading)
                    .then_some(Message::AcceptTerms),
            )
            .padding([9, 16]),
        );
        body = body.push(footer);
        let panel = container(scrollable(body).height(Length::Shrink))
            .max_width(750)
            .max_height((self.window_height - 80.0).max(320.0))
            .padding(26)
            .style(move |_| card_style(pal.bg_popover, pal.border_subtle));
        let backdrop = mouse_area(
            container(space::horizontal())
                .width(Fill)
                .height(Fill)
                .style(|_| container::Style {
                    background: Some(Background::Color(Color::from_rgba(0.0, 0.0, 0.0, 0.5))),
                    ..Default::default()
                }),
        )
        .on_press(Message::CloseTerms);
        stack![
            backdrop,
            container(mouse_area(panel).on_press(Message::NoOp)).center(Fill)
        ]
        .width(Fill)
        .height(Fill)
        .into()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn initial_state_never_implies_consent() {
        let state = TermsUiState::default();
        assert!(!state.open && !state.confirmed && !state.submitting && state.review.is_none());
    }

    #[test]
    fn reviewing_and_dismissing_terms_never_submit_consent() {
        let (mut app, _) = App::new(true);
        let _ = app.update_terms(Message::OpenTerms);
        assert!(app.terms.open && app.terms.loading && !app.terms.confirmed);
        let review: TermsReview = serde_json::from_value(serde_json::json!({
            "terms": {"version": 9, "version_number": 9, "language": "zh-CN", "title": " ", "intro": "", "sections": [], "short_text": "", "privacy_url": "https://support.google.com/gemini"},
            "review_token": "test-only-review",
        })).unwrap();
        let _ = app.update_terms(Message::TermsReviewed(Ok(review)));
        let _ = app.update_terms(Message::AcceptTerms);
        assert!(!app.terms.confirmed && !app.terms.submitting);
        let _ = app.update_terms(Message::ConfirmTerms(true));
        assert!(app.terms.confirmed && !app.terms.submitting);
        let _ = app.update_terms(Message::CloseTerms);
        let _ = app.update_terms(Message::AcceptTerms);
        assert!(!app.terms.open && !app.terms.confirmed && !app.terms.submitting);
    }

    #[test]
    fn failed_stream_clears_misleading_remote_sending_status() {
        let (mut app, _) = App::new(true);
        app.is_streaming = true;
        let mut message = crate::ChatMessage::model(String::new(), String::new(), String::new());
        message.status_text = "Sending remote task…".into();
        app.messages.push(message);
        let _ = app.update_inner(Message::StreamReceived(ipc::StreamEvent::Error(
            "diagnostic".into(),
        )));
        assert!(!app.is_streaming);
        assert!(app.messages.last().unwrap().status_text.is_empty());
        assert!(app.error_banner.as_ref().unwrap().contains("diagnostic"));
    }
}
