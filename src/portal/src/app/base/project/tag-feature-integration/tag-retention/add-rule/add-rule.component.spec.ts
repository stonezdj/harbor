// Copyright Project Harbor Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { TranslateModule, TranslateService } from '@ngx-translate/core';
import { AddRuleComponent } from './add-rule.component';
import { CUSTOM_ELEMENTS_SCHEMA } from '@angular/core';
import {
    BrowserAnimationsModule,
    NoopAnimationsModule,
} from '@angular/platform-browser/animations';
import { ClarityModule } from '@clr/angular';
import { FormsModule } from '@angular/forms';
import { RouterTestingModule } from '@angular/router/testing';
import { provideHttpClientTesting } from '@angular/common/http/testing';
import { TagRetentionService } from '../tag-retention.service';
import { ErrorHandler } from '../../../../../shared/units/error-handler';
import { InlineAlertComponent } from '../../../../../shared/components/inline-alert/inline-alert.component';
import {
    provideHttpClient,
    withInterceptorsFromDi,
} from '@angular/common/http';
describe('AddRuleComponent', () => {
    let component: AddRuleComponent;
    let fixture: ComponentFixture<AddRuleComponent>;
    const mockTagRetentionService = {};

    beforeEach(() => {
        TestBed.configureTestingModule({
            schemas: [CUSTOM_ELEMENTS_SCHEMA],
            declarations: [AddRuleComponent, InlineAlertComponent],
            imports: [
                BrowserAnimationsModule,
                ClarityModule,
                TranslateModule.forRoot(),
                FormsModule,
                RouterTestingModule,
                NoopAnimationsModule,
            ],
            providers: [
                TranslateService,
                ErrorHandler,
                {
                    provide: TagRetentionService,
                    useValue: mockTagRetentionService,
                },
                provideHttpClient(withInterceptorsFromDi()),
                provideHttpClientTesting(),
            ],
        }).compileComponents();
    });

    beforeEach(() => {
        fixture = TestBed.createComponent(AddRuleComponent);
        component = fixture.componentInstance;
        fixture.detectChanges();
    });

    it('should create', () => {
        expect(component).toBeTruthy();
    });

    it('saves literal regex input independently of repository scope', async () => {
        component.open();
        component.rule.template = 'always';
        fixture.detectChanges();
        await fixture.whenStable();

        const checkbox: HTMLInputElement = fixture.nativeElement.querySelector(
            '#retention-tag-regex'
        );
        expect(checkbox.checked).toBe(false);
        checkbox.click();
        fixture.detectChanges();
        await fixture.whenStable();

        const input: HTMLInputElement =
            fixture.nativeElement.querySelector('#tags');
        const expression = '^v[1-9]{1,3}([, ]|$)';
        input.value = expression;
        input.dispatchEvent(new Event('input'));
        const submit = spyOn(component.clickAdd, 'emit');
        component.add();

        expect(submit).toHaveBeenCalledWith(component.rule);
        expect(component.rule.tag_selectors[0].kind).toBe('regex');
        expect(component.rule.tag_selectors[0].pattern).toBe(expression);
        expect(component.tagsInput).toBe(expression);
        expect(component.rule.scope_selectors.repository[0].kind).toBe(
            'doublestar'
        );
    });
});
